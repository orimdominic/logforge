package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

type pooler struct {
	rand  *rand.Rand
	count int
}

func (p pooler) Statuses() ([]int, []int) {
	pool := []int{200, 201, 404, 429, 500, 502, 503}
	weights := []int{60, 70, 78, 83, 86, 88, 90}
	return pool, weights
}

func (p pooler) IPs() ([]string, []int) {
	ips := []string{
		"192.168.1.10", "10.0.0.25", "172.16.0.50", "192.168.0.100", "8.8.8.8",
		"1.1.1.1", "172.20.10.5", "10.10.10.10", "192.168.10.20", "172.31.255.1",
		"203.0.113.15", "198.51.100.25", "192.0.2.50", "10.1.2.3", "192.168.2.200",
		"172.18.5.10", "8.8.4.4", "1.0.0.1", "10.20.30.40", "192.168.100.1",
	}
	weights := []int{
		32, 35, 38, 41, 45,
		48, 52, 55, 59, 63,
		66, 70, 74, 78, 82,
		86, 90, 94, 97, 100,
	}

	return ips, weights
}

func (p pooler) ReqPaths() []string {
	return []string{
		"/api/users",
		"/api/products",
		"/api/auth/login",
		"/api/auth/logout",
		"/api/orders",
		"/api/payments",
		"/api/categories",
		"/api/search?q=golang",
		"/api/profile",
		"/api/settings",
		"/api/notifications",
		"/api/health",
	}
}

func (p pooler) UserIDs() []string {
	ids := make([]string, 500)
	for i := range 500 {
		id := strconv.Itoa(i + 1)
		padding := strings.Repeat("0", 3-len(id))
		ids[i] = fmt.Sprintf(`user="user_%s%s"`, padding, id)
	}
	return ids
}

func (p pooler) Regions() []string {
	return []string{
		`region="us-east-1"`,
		`region="us-east-2"`,
		`region="us-west-1"`,
		`region="us-west-2"`,
		`region="eu-west-1"`,
		`region="eu-central-1"`,
	}
}

func (p pooler) UnicodePhrases() []string {
	return []string{
		`note="a beautiful façade"`,
		`query="a façade"`,
		`note="sunny mañana"`,
		`query="naïvete"`,
		`note="naïve"`,
		`query="café résumé"`,
		`note="naïve 京"`,
		`note="café owners"`,
		`query="東京"`,
		`query="café 京"`,
	}
}

func (p pooler) InvalidLines() ([]string, []string) {
	lines := []string{
		"CORRUPT_LINE_WITHOUT_TIMESTAMP_OR_FIELDS ::",
		"[timestamp] INFO ip=1.2.3.4 oop",
		`[timestamp] INFO note="café résumé`,
		"[timestamp] INFO status=abc",
		"[timestamp] INFO latency_ms=soon",
		"[timestamp] TRACE ip=1.2.3.",
	}
	names := []string{
		"garbage_first",
		"token_without_equals",
		"unterminated_quote",
		"non_numeric_status_code",
		"non_numeric_latency",
		"unknown_level",
	}

	return lines, names
}

func (p pooler) Levels() []string {
	return []string{"DEBUG", "INFO", "WARN", "ERROR"}
}

func (p pooler) Methods() []string {
	return []string{"GET", "PUT", "POST", "PATCH", "DELETE"}
}
