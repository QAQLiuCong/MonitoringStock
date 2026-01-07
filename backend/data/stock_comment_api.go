package data

import (
	"encoding/json"
	"fmt"
	"go-stock/backend/logger"
	"go-stock/backend/models"
	"net/url"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

type StockCommentApi struct{}

func NewStockCommentApi() *StockCommentApi {
	return &StockCommentApi{}
}

// resolveStockCode 尝试将关键词解析为股票代码
func (s *StockCommentApi) resolveStockCode(keyword string) string {
	// 1. If keyword is 6 digits, assume it's a code
	if len(keyword) == 6 && isDigit(keyword) {
		return keyword
	}
	
	// 2. Try Sina Suggest
	url := fmt.Sprintf("http://suggest3.sinajs.cn/suggest/type=&key=%s", keyword)
	client := resty.New()
	client.SetTimeout(3 * time.Second)
	resp, err := client.R().
		SetHeader("Referer", "https://finance.sina.com.cn/").
		Get(url)
		
	if err != nil {
		return ""
	}
	
	// Sina returns GBK. We need to handle it if it's not ASCII.
	// But stock codes are ASCII.
	body := string(resp.Body()) 
	// var suggestdata="茅台,11,600519,sh600519,...";
	
	if strings.Contains(body, ",") {
		parts := strings.Split(body, ",")
		if len(parts) > 3 {
			// parts[2] is usually the 6 digit code (e.g. 600519)
			code := parts[2]
			if len(code) == 6 && isDigit(code) {
				return code
			}
		}
	}
	
	return ""
}

type gubaResponse struct {
	Re []struct {
		PostId           int64  `json:"post_id"`
		PostTitle        string `json:"post_title"`
		PostClickCount   int    `json:"post_click_count"`
		PostCommentCount int    `json:"post_comment_count"`
		PostLastTime     string `json:"post_last_time"`
		PostPublishTime  string `json:"post_publish_time"`
		PostUser         struct {
			UserNickname string `json:"user_nickname"`
		} `json:"post_user"`
	} `json:"re"`
}

/**
 * GetStockComments 获取指定股票的股吧评论
 * @param stockCode 股票代码
 * @param page 页码
 * @return []models.StockComment 评论列表
 */
func (s *StockCommentApi) GetStockComments(stockCode string, page int) []models.StockComment {
	// Simple code cleaning
	cleanCode := stockCode
	if len(stockCode) == 8 && (strings.HasPrefix(stockCode, "sh") || strings.HasPrefix(stockCode, "sz")) {
		cleanCode = stockCode[2:]
	} else if len(stockCode) == 5 && isDigit(stockCode) {
		// HK stocks often passed as 5 digits in some systems, but Eastmoney needs hk+5digits
		cleanCode = "hk" + stockCode
	}
	
	// Default URL construction
	url := fmt.Sprintf("http://guba.eastmoney.com/list,%s,f_%d.html", cleanCode, page)
	if page <= 1 {
		url = fmt.Sprintf("http://guba.eastmoney.com/list,%s.html", cleanCode)
	}

	client := resty.New()
	client.SetTimeout(10 * time.Second)
	resp, err := client.R().
		SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
		Get(url)

	if err != nil {
		logger.SugaredLogger.Errorf("Failed to fetch guba: %v", err)
		return nil
	}

	body := string(resp.Body())

	// Extract JSON manually to handle nested braces correctly
	jsonStr := extractJson(body)
	var comments []models.StockComment

	if jsonStr != "" {
		var gubaResp gubaResponse
		err := json.Unmarshal([]byte(jsonStr), &gubaResp)
		if err != nil {
			logger.SugaredLogger.Errorf("Failed to unmarshal guba json: %v", err)
			return nil
		}

		for _, item := range gubaResp.Re {
			comments = append(comments, models.StockComment{
				Title:        item.PostTitle,
				Url:          fmt.Sprintf("http://guba.eastmoney.com/news,%s,%d.html", cleanCode, item.PostId),
				ReadCount:    item.PostClickCount,
				CommentCount: item.PostCommentCount,
				Author:       item.PostUser.UserNickname,
				PublishTime:  item.PostPublishTime,
				LastTime:     item.PostLastTime,
				StockCode:    cleanCode,
			})
		}
	} else {
		logger.SugaredLogger.Warnf("No article_list found in %s", url)
	}

	return comments
}

/**
 * SearchStockComments 根据关键词搜索股吧评论
 * @param keyword 搜索关键词
 * @param page 页码
 * @return []models.StockComment 评论列表
 */
func (s *StockCommentApi) SearchStockComments(keyword string, page int) []models.StockComment {
	// 直接使用东方财富搜索 API (JSONP) 进行全站股吧搜索
	// 不再尝试解析股票代码跳转到特定贴吧，以满足用户“搜索”的需求

	// API 参数
	param := map[string]interface{}{
		"uid":       "",
		"keyword":   keyword,
		"type":      []string{"guba"}, // 搜索股吧
		"pageIndex": page,
		"pageSize":  20,
		"sort":      "default", // 默认排序
	}
	paramJson, _ := json.Marshal(param)

	apiUrl := "https://search-api-web.eastmoney.com/search/jsonp"
	vals := url.Values{}
	vals.Add("cb", "jQuery123") // 回调函数名
	vals.Add("param", string(paramJson))

	fullUrl := apiUrl + "?" + vals.Encode()

	client := resty.New()
	client.SetTimeout(10 * time.Second)
	resp, err := client.R().
		SetHeader("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36").
		SetHeader("Referer", "https://so.eastmoney.com/").
		Get(fullUrl)

	if err != nil {
		logger.SugaredLogger.Errorf("Failed to search from API: %v", err)
		return nil
	}

	body := string(resp.Body())

	// 处理 JSONP: 去掉 jQuery123(...)
	start := strings.Index(body, "(")
	end := strings.LastIndex(body, ")")
	if start == -1 || end == -1 {
		logger.SugaredLogger.Warnf("Invalid JSONP response: %s", body)
		return nil
	}

	jsonStr := body[start+1 : end]

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		logger.SugaredLogger.Errorf("Failed to unmarshal search json: %v", err)
		return nil
	}

	// 检查是否有 result 字段
	resData, ok := result["result"].(map[string]interface{})
	if !ok {
		logger.SugaredLogger.Warnf("No 'result' field in response")
		return nil
	}

	// 获取 guba 列表
	gubaList, ok := resData["guba"].([]interface{})
	if !ok || len(gubaList) == 0 {
		return nil
	}

	var comments []models.StockComment
	for _, item := range gubaList {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		// 提取字段
		title, _ := itemMap["Title"].(string)
		content, _ := itemMap["Content"].(string)
		itemUrl, _ := itemMap["Url"].(string)
		showTime, _ := itemMap["ShowTime"].(string)
		author, _ := itemMap["UserNickname"].(string)
		stockName, _ := itemMap["StockName"].(string)
		stockCodeStr, _ := itemMap["StockCode"].(string)
		readCountStr, _ := itemMap["ReadCount"].(string)       // API 可能返回字符串或数字
		commentCountStr, _ := itemMap["CommentCount"].(string) // API 可能返回字符串或数字

		// 简单的格式转换
		readCount := 0
		commentCount := 0
		fmt.Sscanf(readCountStr, "%d", &readCount)
		fmt.Sscanf(commentCountStr, "%d", &commentCount)

		// 移除 content 中的 HTML 标签（如果有）
		// 这里简单处理，实际可能需要更复杂的正则
		content = strings.ReplaceAll(content, "<em>", "")
		content = strings.ReplaceAll(content, "</em>", "")

		title = strings.ReplaceAll(title, "<em>", "")
		title = strings.ReplaceAll(title, "</em>", "")

		comments = append(comments, models.StockComment{
			Title:        title,
			Url:          itemUrl,
			Content:      content,
			Author:       author,
			PublishTime:  showTime,
			LastTime:     showTime,
			StockName:    stockName,
			StockCode:    stockCodeStr,
			ReadCount:    readCount,
			CommentCount: commentCount,
		})
	}

	return comments
}

func extractJson(body string) string {
	prefix := "var article_list="
	start := strings.Index(body, prefix)
	if start == -1 {
		return ""
	}
	start += len(prefix)
	// skip whitespace
	for start < len(body) && (body[start] == ' ' || body[start] == '\n' || body[start] == '\r') {
		start++
	}

	if start >= len(body) || body[start] != '{' {
		return ""
	}

	// Count braces
	count := 0
	for i := start; i < len(body); i++ {
		if body[i] == '{' {
			count++
		} else if body[i] == '}' {
			count--
			if count == 0 {
				return body[start : i+1]
			}
		}
	}
	return ""
}

func isDigit(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
