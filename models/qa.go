package models

// Question 表示一个问题和答案对
type Question struct {
	ID       int      `json:"id"`
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
	Keywords []string `json:"keywords"` // 关键词用于匹配
}

// AskRequest 用户提问请求
type AskRequest struct {
	Question string `json:"question"`
}

// AskResponse 问答响应
type AskResponse struct {
	Question     string `json:"question"`
	Answer       string `json:"answer"`
	Matched      bool   `json:"matched"`       // 是否匹配到答案
	AnswerSource string `json:"answer_source"` // 答案来源: gemini_ai 或 local_db
}

// AddQuestionRequest 添加问题请求
type AddQuestionRequest struct {
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
	Keywords []string `json:"keywords"`
}

// Response 通用响应
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

