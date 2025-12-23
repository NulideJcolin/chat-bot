package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/jiakailin/QARobot/models"
	"github.com/jiakailin/QARobot/service"
)

// QAHandler 问答处理器
type QAHandler struct {
	qaService     *service.QAService
	geminiService *service.GeminiService
}

// NewQAHandler 创建问答处理器
func NewQAHandler(qaService *service.QAService, geminiService *service.GeminiService) *QAHandler {
	return &QAHandler{
		qaService:     qaService,
		geminiService: geminiService,
	}
}

// HealthCheck 健康检查
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.Response{
		Success: true,
		Message: "问答机器人服务正常运行",
	})
}

// AskQuestion 处理用户提问
func (h *QAHandler) AskQuestion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.AskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.Response{
			Success: false,
			Message: "请求格式错误",
		})
		return
	}

	if req.Question == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.Response{
			Success: false,
			Message: "问题不能为空",
		})
		return
	}

	var answer string
	var matched bool
	var answerSource string

	// 优先使用 Gemini AI
	if h.geminiService.IsEnabled() {
		geminiAnswer, err := h.geminiService.Ask(req.Question)
		if err == nil {
			answer = geminiAnswer
			matched = true
			answerSource = "gemini_ai"
		} else {
			// Gemini 失败，回退到本地问答库
			answer, matched = h.qaService.FindAnswer(req.Question)
			answerSource = "local_db"
			// 记录错误但不返回给用户
			if !matched {
				answer = "抱歉，AI服务暂时不可用，本地问答库也未找到相关答案。错误：" + err.Error()
			}
		}
	} else {
		// 使用本地问答库
		answer, matched = h.qaService.FindAnswer(req.Question)
		answerSource = "local_db"
	}

	response := models.AskResponse{
		Question:     req.Question,
		Answer:       answer,
		Matched:      matched,
		AnswerSource: answerSource,
	}

	json.NewEncoder(w).Encode(models.Response{
		Success: true,
		Message: "查询成功",
		Data:    response,
	})
}

// GetAllQuestions 获取所有问题
func (h *QAHandler) GetAllQuestions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	questions := h.qaService.GetAllQuestions()

	json.NewEncoder(w).Encode(models.Response{
		Success: true,
		Message: "获取成功",
		Data:    questions,
	})
}

// AddQuestion 添加新问题
func (h *QAHandler) AddQuestion(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req models.AddQuestionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.Response{
			Success: false,
			Message: "请求格式错误",
		})
		return
	}

	if req.Question == "" || req.Answer == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.Response{
			Success: false,
			Message: "问题和答案不能为空",
		})
		return
	}

	newQuestion := h.qaService.AddQuestion(req.Question, req.Answer, req.Keywords)

	json.NewEncoder(w).Encode(models.Response{
		Success: true,
		Message: "添加成功",
		Data:    newQuestion,
	})
}
