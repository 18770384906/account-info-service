package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// GetUserInfo 获取用户信息
func GetUserInfo(userID int, wpsSid string) ([]byte, error) {
	client := getProxyClient()
	url := fmt.Sprintf("https://account.wps.cn/api/user/%d", userID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 设置请求头 (WPS-2版本)
	setCommonHeaders(req, wpsSid)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API请求失败，状态码: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result["result"] != "ok" {
		return nil, fmt.Errorf("获取用户信息失败: %v", result)
	}

	return json.Marshal(result)
}
