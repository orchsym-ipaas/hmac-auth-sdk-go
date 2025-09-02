package hmac

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// createDateHeader 创建符合 RFC1123 格式的日期头
func createDateHeader() string {
	return time.Now().UTC().Format(time.RFC1123)
}

// md5HashBase64 计算字符串的 MD5 哈希并返回 base64 编码
func md5HashBase64(data string) string {
	hash := md5.Sum([]byte(data))
	return base64.StdEncoding.EncodeToString(hash[:])
}

// sha256HashBase64 使用 HMAC-SHA256 计算签名并返回 base64 编码
func sha256HashBase64(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// extractPath 提取 URL 路径，移除环境前缀
func extractPath(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	
	path := parsedURL.Path
	if parsedURL.RawQuery != "" {
		path += "?" + parsedURL.RawQuery
	}
	
	// 移除环境前缀（如 /env-101/）
	re := regexp.MustCompile(`^/env-\d+/`)
	return re.ReplaceAllString(path, "/"), nil
}

// GenerateRequestHeaders 生成 HMAC 认证所需的请求头
func GenerateRequestHeaders(username, secret, requestMethod, urlStr string) (map[string]string, error) {
	algorithm := "hmac-sha256"
	headers := "X-Date Content-md5 request-line"
	
	dateHeader := createDateHeader()
	
	path, err := extractPath(urlStr)
	if err != nil {
		return nil, err
	}
	
	// 计算 Content-MD5
	base64md5 := md5HashBase64(path)
	
	// 构建请求行
	requestLine := strings.ToUpper(requestMethod) + " " + path
	
	// 构建签名字符串
	signatureString := "X-Date: " + dateHeader + "\n" +
		"Content-md5: " + base64md5 + "\n" +
		requestLine
	
	// 计算签名
	signatureHash := sha256HashBase64(signatureString, secret)
	
	// 构建认证头
	authHeader := fmt.Sprintf(
		`hmac username="%s",algorithm="%s",headers="%s",signature="%s"`,
		username, algorithm, headers, signatureHash,
	)
	
	// 返回请求头
	requestHeaders := map[string]string{
		"Authorization": authHeader,
		"X-Date":        dateHeader,
		"Content-md5":   base64md5,
	}
	
	return requestHeaders, nil
}
