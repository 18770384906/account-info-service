package api

import (
	"crypto/md5"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	AccessID  = "AK20230629HENRRS"
	SecretKey = "d99b7a674c459896ea89b2dcf74d742f"
)

// generateSignatureV2 生成WPS-2版本的签名
func generateSignatureV2(method, uri, wpsSid string) string {
	// 计算Content-Md5 (使用URI计算)
	contentMD5 := calculateMD5(uri)

	// 固定Content-Type
	contentType := "application/json"

	// 生成GMT时间
	date := time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")

	// 计算签名
	sha := sha1.New()
	sha.Write([]byte(SecretKey))
	sha.Write([]byte(contentMD5))
	sha.Write([]byte(contentType))
	sha.Write([]byte(date))
	signature := hex.EncodeToString(sha.Sum(nil))

	return fmt.Sprintf("WPS-2:%s:%s", AccessID, signature)
}

// calculateMD5 计算字符串的MD5值
func calculateMD5(s string) string {
	hash := md5.New()
	hash.Write([]byte(s))
	return hex.EncodeToString(hash.Sum(nil))
}

// setCommonHeaders 设置公共请求头 (WPS-2版本)
func setCommonHeaders(req *http.Request, wpsSid string) {
	// 设置Cookie
	req.AddCookie(&http.Cookie{Name: "wps_sid", Value: wpsSid})

	// 计算URI (包含查询参数)
	uri := req.URL.Path
	if req.URL.RawQuery != "" {
		uri = uri + "?" + req.URL.RawQuery
	}

	// 生成签名
	authHeader := generateSignatureV2(req.Method, uri, wpsSid)

	// 设置必要头信息
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Md5", calculateMD5(uri))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("DATE", time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"))
	req.Header.Set("Origin", "https://info.wps.cn")
}

// IsLogin 检查用户是否登录
func IsLogin(wpsSid string) (int, error) {
	client := getProxyClient()
	req, err := http.NewRequest("GET", "https://account.wps.cn/api/v3/islogin", nil)
	if err != nil {
		return 0, err
	}

	// 设置请求头 (WPS-2版本)
	setCommonHeaders(req, wpsSid)

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API请求失败，状态码: %d", resp.StatusCode)
	}

	var result struct {
		Result    string `json:"result"`
		Userid    int    `json:"userid"`
		Companyid int    `json:"companyid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	if result.Result != "ok" {
		return 0, fmt.Errorf("用户未登录")
	}

	return result.Userid, nil
}
