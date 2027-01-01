package models

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/check.v1"
)

func (s *ModelsSuite) TestAttachment(c *check.C) {
	ptx := PhishingTemplateContext{
		BaseRecipient: BaseRecipient{
			FirstName: "Foo",
			LastName:  "Bar",
			Email:     "foo@bar.com",
			Position:  "Space Janitor",
		},
		BaseURL:     "http://testurl.com",
		URL:         "http://testurl.com/?rid=1234567",
		TrackingURL: "http://testurl.local/track?rid=1234567",
		Tracker:     "<img alt='' style='display: none' src='http://testurl.local/track?rid=1234567'/>",
		From:        "From Address",
		RId:         "1234567",
	}

	files, err := ioutil.ReadDir("testdata")
	if err != nil {
		log.Fatalf("Failed to open attachment folder 'testdata': %v\n", err)
	}
	for _, ff := range files {
		if !ff.IsDir() && !strings.Contains(ff.Name(), "templated") {
			fname := ff.Name()
			fmt.Printf("Checking attachment file -> %s\n", fname)
			data := readFile("testdata/" + fname)
			if filepath.Ext(fname) == ".b64" {
				fname = fname[:len(fname)-4]
			}
			a := Attachment{
				Content: data,
				Name:    fname,
			}
			t, err := a.ApplyTemplate(ptx)
			c.Assert(err, check.Equals, nil)
			c.Assert(a.vanillaFile, check.Equals, strings.Contains(fname, "without-vars"))
			c.Assert(a.vanillaFile, check.Not(check.Equals), strings.Contains(fname, "with-vars"))

			// Verfify template was applied as expected
			tt, err := ioutil.ReadAll(t)
			if err != nil {
				log.Fatalf("Failed to parse templated file '%s': %v\n", fname, err)
			}
			expectedOutput := readFile("testdata/" + strings.TrimSuffix(ff.Name(), filepath.Ext(ff.Name())) + ".templated" + filepath.Ext(ff.Name())) // e.g text-file-with-vars.templated.txt
			expectedBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(expectedOutput))
			c.Assert(err, check.Equals, nil)
			assertAttachmentEqual(c, fname, tt, expectedBytes)
		}
	}
}

// assertAttachmentEqual 比较模板渲染结果。
// xlsx/docx 本质是 zip 容器:压缩参数、条目时间戳等元数据会让字节级比较
// 出现假失败,因此对 zip 类附件比较解压后的条目名称与内容;其他格式仍按
// 原始字节比较(base64 编码后比对,便于输出可读差异)。
func assertAttachmentEqual(c *check.C, name string, actual, expected []byte) {
	az, aerr := zip.NewReader(bytes.NewReader(actual), int64(len(actual)))
	ez, eerr := zip.NewReader(bytes.NewReader(expected), int64(len(expected)))
	if aerr == nil && eerr == nil {
		am, em := map[string][]byte{}, map[string][]byte{}
		for _, f := range az.File {
			rc, err := f.Open()
			c.Assert(err, check.Equals, nil)
			b, err := ioutil.ReadAll(rc)
			rc.Close()
			c.Assert(err, check.Equals, nil)
			am[f.Name] = b
		}
		for _, f := range ez.File {
			rc, err := f.Open()
			c.Assert(err, check.Equals, nil)
			b, err := ioutil.ReadAll(rc)
			rc.Close()
			c.Assert(err, check.Equals, nil)
			em[f.Name] = b
		}
		c.Assert(len(am), check.Equals, len(em), check.Commentf("%s: zip 条目数不同", name))
		for k, av := range am {
			ev, ok := em[k]
			c.Assert(ok, check.Equals, true, check.Commentf("%s: 缺少条目 %s", name, k))
			c.Assert(av, check.DeepEquals, ev, check.Commentf("%s: 条目内容不同 %s", name, k))
		}
		return
	}
	c.Assert(base64.StdEncoding.EncodeToString(actual), check.Equals,
		base64.StdEncoding.EncodeToString(expected), check.Commentf("%s: 内容不同", name))
}

func readFile(fname string) string {
	f, err := os.Open(fname)
	if err != nil {
		log.Fatalf("Failed to open file '%s': %v\n", fname, err)
	}
	reader := bufio.NewReader(f)
	content, err := ioutil.ReadAll(reader)
	if err != nil {
		log.Fatalf("Failed to read file '%s': %v\n", fname, err)
	}
	data := ""
	if filepath.Ext(fname) == ".b64" {
		data = string(content)
	} else {
		data = base64.StdEncoding.EncodeToString(content)
	}
	return data
}

// 附件执行事件写入：只记录事件，不改动结果状态（统计口径稳定）
func (s *ModelsSuite) TestHandleAttachmentExecuted(c *check.C) {
	camp := s.createCampaign(c)
	r := camp.Results[0]
	html := base64.StdEncoding.EncodeToString([]byte("<html><body>doc</body></html>"))
	ta, err := CreateTrackedAttachment(camp.Id, r.RId, "doc.html", html, "text/html")
	c.Assert(err, check.Equals, nil)

	err = ta.HandleAttachmentExecuted(EventDetails{Browser: map[string]string{"address": "1.2.3.4"}})
	c.Assert(err, check.Equals, nil)

	full, err := GetCampaign(camp.Id, camp.UserId)
	c.Assert(err, check.Equals, nil)
	found := false
	for _, ev := range full.Events {
		if ev.Message == EventAttachmentExecuted {
			found = true
		}
	}
	c.Assert(found, check.Equals, true)
	got, err := GetResult(r.RId)
	c.Assert(err, check.Equals, nil)
	c.Assert(got.Status, check.Equals, StatusSending)
}
