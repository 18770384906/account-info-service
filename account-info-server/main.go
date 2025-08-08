package main

import (
	"account-info-server/api"
	"fmt"
	"net/http"
	"net/url"
)

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/myinfo", myInfoHandler)

	fmt.Println("Mock WPS Server running at http://127.0.0.1:8081")
	http.ListenAndServe(":8081", nil)
}

// 首页，检查登录状态
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// 尝试从URL参数获取wps_sid
	wpsSid := r.URL.Query().Get("wps_sid")
	if wpsSid == "" {
		// 尝试从Cookie获取
		cookie, err := r.Cookie("wps_sid")
		if err == nil && cookie.Value != "" {
			wpsSid = cookie.Value
		}
	}

	if wpsSid == "" {
		// 没登录，跳转登录页，将当前URL作为回调地址
		currentURL := "http://" + r.Host + r.URL.Path
		cb := url.QueryEscape(currentURL)
		redirectURL := fmt.Sprintf("https://account.wps.cn/?wps_sid=1&cb=%s", cb)
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}

	// 检查登录状态
	userID, err := api.IsLogin(wpsSid)
	if err != nil || userID == 0 {
		// 登录状态无效，跳转登录页
		currentURL := "http://" + r.Host + r.URL.Path
		cb := url.QueryEscape(currentURL)
		redirectURL := fmt.Sprintf("https://account.wps.cn/?wps_sid=1&cb=%s", cb)
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}

	// 设置cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "wps_sid",
		Value:    wpsSid,
		Path:     "/",
		Domain:   "info.wps.cn",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   true,
		MaxAge:   3600 * 24,
	})

	// 已登录，跳转个人信息页
	http.Redirect(w, r, "/api/myinfo", http.StatusFound)
}

// 返回用户信息
func myInfoHandler(w http.ResponseWriter, r *http.Request) {
	// 尝试从URL参数获取wps_sid
	wpsSid := r.URL.Query().Get("wps_sid")
	if wpsSid == "" {
		// 尝试从Cookie获取
		cookie, err := r.Cookie("wps_sid")
		if err != nil || cookie.Value == "" {
			http.Error(w, "未登录", http.StatusUnauthorized)
			return
		}
		wpsSid = cookie.Value
	}

	userID, err := api.IsLogin(wpsSid)
	if err != nil || userID == 0 {
		http.Error(w, "登录会话无效", http.StatusUnauthorized)
		return
	}

	data, err := api.GetUserInfo(userID, wpsSid)
	if err != nil {
		http.Error(w, "获取用户信息失败", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}
