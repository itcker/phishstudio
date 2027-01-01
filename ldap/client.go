// Package ldap 提供企业目录服务（LDAP/AD，轻量目录访问协议）的真实客户端。
// 接口 models.DirectoryClient 定义在使用方，本包只做实现——
// 这样同步逻辑的单测可以用假目录跑，无需真实 AD。
package ldap

import (
	"crypto/tls"
	"fmt"
	"strings"

	gldap "github.com/go-ldap/ldap/v3"
	"github.com/gophish/gophish/models"
)

// Client 是 models.DirectoryClient 的 go-ldap 实现
type Client struct {
	cfg  *models.LDAPConfig
	conn *gldap.Conn
}

// NewClient 按配置构造目录客户端（尚未连接）
func NewClient(cfg *models.LDAPConfig) *Client {
	return &Client{cfg: cfg}
}

// Connect 建立连接：ldaps 走 TLS 直连，starttls 在明文连接上协商升级，
// none 保持明文（仅内网可信环境使用）
func (c *Client) Connect() error {
	scheme := "ldap"
	if c.cfg.Encryption == "ldaps" {
		scheme = "ldaps"
	}
	conn, err := gldap.DialURL(fmt.Sprintf("%s://%s:%d", scheme, c.cfg.Host, c.cfg.Port),
		gldap.DialWithTLSConfig(&tls.Config{InsecureSkipVerify: c.cfg.SkipVerify}))
	if err != nil {
		return err
	}
	c.conn = conn
	if c.cfg.Encryption == "starttls" {
		if err := conn.StartTLS(&tls.Config{InsecureSkipVerify: c.cfg.SkipVerify}); err != nil {
			conn.Close()
			c.conn = nil
			return err
		}
	}
	return nil
}

// Bind 用配置的绑定账号登录目录
func (c *Client) Bind() error {
	return c.conn.Bind(c.cfg.BindDN, c.cfg.BindPass)
}

// Search 从 baseDN 起按过滤器取员工条目。按 500 条一页分页拉取（绕过目录
// 服务端的单响应大小上限），结果仍在内存中全量缓冲；单企业目录的员工量级
// 足够放下。属性映射与姓名拆分也在此完成。
func (c *Client) Search(baseDN, filter string, attrs []string, sizeLimit int) ([]models.DirectoryEntry, error) {
	sr := gldap.NewSearchRequest(
		baseDN,
		gldap.ScopeWholeSubtree, gldap.NeverDerefAliases,
		sizeLimit, 0, false,
		filter, attrs, nil)
	res, err := c.conn.SearchWithPaging(sr, 500)
	if err != nil {
		return nil, err
	}
	entries := make([]models.DirectoryEntry, 0, len(res.Entries))
	for _, e := range res.Entries {
		first, last := models.SplitName(e.GetEqualFoldAttributeValue(c.cfg.AttrName))
		entries = append(entries, models.DirectoryEntry{
			Email:      strings.ToLower(strings.TrimSpace(e.GetEqualFoldAttributeValue(c.cfg.AttrEmail))),
			FirstName:  first,
			LastName:   last,
			Position:   e.GetEqualFoldAttributeValue(c.cfg.AttrTitle),
			Department: e.GetEqualFoldAttributeValue(c.cfg.AttrDept),
		})
	}
	return entries, nil
}

// Close 关闭连接
func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
