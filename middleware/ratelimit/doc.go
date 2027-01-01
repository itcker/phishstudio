// Package ratelimit 提供基于令牌桶算法的 POST 请求频率限制中间件，
// 用于登录等敏感操作的频率控制以防止滥用。
// 客户端记录存储在加锁的 map 中，通过后台协程定期清理过期条目。
// GET 请求不受频率限制。
package ratelimit
