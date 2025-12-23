package service

import (
	"strings"
	"sync"

	"github.com/jiakailin/QARobot/models"
)

// QAService 问答服务
type QAService struct {
	questions []models.Question
	mu        sync.RWMutex
	nextID    int
}

// NewQAService 创建新的问答服务
func NewQAService() *QAService {
	service := &QAService{
		questions: []models.Question{},
		nextID:    1,
	}
	// 初始化一些默认问答
	service.initDefaultQuestions()
	return service
}

// initDefaultQuestions 初始化默认问答库
func (s *QAService) initDefaultQuestions() {
	defaultQuestions := []models.Question{
		{
			ID:       s.getNextID(),
			Question: "你好",
			Answer:   "你好！我是问答机器人，有什么可以帮助你的吗？",
			Keywords: []string{"你好", "您好", "hi", "hello"},
		},
		{
			ID:       s.getNextID(),
			Question: "你叫什么名字？",
			Answer:   "我是QA机器人，一个简单的问答助手。",
			Keywords: []string{"名字", "叫什么", "是谁"},
		},
		{
			ID:       s.getNextID(),
			Question: "你能做什么？",
			Answer:   "我可以回答你的问题。你可以问我任何事情，如果我知道答案，我会告诉你。",
			Keywords: []string{"能做什么", "功能", "用途", "作用"},
		},
		{
			ID:       s.getNextID(),
			Question: "今天天气怎么样？",
			Answer:   "抱歉，我目前还不能查询实时天气信息。你可以访问天气网站获取准确信息。",
			Keywords: []string{"天气", "气温", "下雨"},
		},
		{
			ID:       s.getNextID(),
			Question: "谢谢",
			Answer:   "不客气！很高兴能帮助你。如果还有其他问题，随时问我！",
			Keywords: []string{"谢谢", "感谢", "thanks"},
		},
	}

	s.questions = defaultQuestions
	s.nextID = len(defaultQuestions) + 1
}

// getNextID 获取下一个ID
func (s *QAService) getNextID() int {
	id := s.nextID
	s.nextID++
	return id
}

// FindAnswer 查找问题的答案
func (s *QAService) FindAnswer(question string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	question = strings.TrimSpace(strings.ToLower(question))

	// 首先尝试精确匹配
	for _, qa := range s.questions {
		if strings.ToLower(qa.Question) == question {
			return qa.Answer, true
		}
	}

	// 然后尝试关键词匹配
	maxMatch := 0
	var bestAnswer string
	for _, qa := range s.questions {
		matchCount := 0
		for _, keyword := range qa.Keywords {
			if strings.Contains(question, strings.ToLower(keyword)) {
				matchCount++
			}
		}
		if matchCount > maxMatch {
			maxMatch = matchCount
			bestAnswer = qa.Answer
		}
	}

	if maxMatch > 0 {
		return bestAnswer, true
	}

	return "抱歉，我还不知道这个问题的答案。你可以换个方式问问我，或者联系管理员添加新的问答。", false
}

// GetAllQuestions 获取所有问题
func (s *QAService) GetAllQuestions() []models.Question {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// 返回副本
	questions := make([]models.Question, len(s.questions))
	copy(questions, s.questions)
	return questions
}

// AddQuestion 添加新问题
func (s *QAService) AddQuestion(question, answer string, keywords []string) models.Question {
	s.mu.Lock()
	defer s.mu.Unlock()

	newQuestion := models.Question{
		ID:       s.getNextID(),
		Question: question,
		Answer:   answer,
		Keywords: keywords,
	}

	s.questions = append(s.questions, newQuestion)
	return newQuestion
}

