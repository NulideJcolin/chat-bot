package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/jiakailin/QARobot/config"
	"github.com/jiakailin/QARobot/handlers"
	"github.com/jiakailin/QARobot/service"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("❌ 加载配置文件失败: %v", err)
	}

	// 初始化 Gemini 服务
	geminiService := service.NewGeminiService(cfg.Gemini.APIKey, cfg.Gemini.Model)

	// 初始化问答服务
	qaService := service.NewQAService()

	// 创建路由
	router := mux.NewRouter()
	qaHandler := handlers.NewQAHandler(qaService, geminiService)

	// 注册路由
	router.HandleFunc("/api/health", handlers.HealthCheck).Methods("GET")
	router.HandleFunc("/api/qa/ask", qaHandler.AskQuestion).Methods("POST")
	router.HandleFunc("/api/qa/questions", qaHandler.GetAllQuestions).Methods("GET")
	router.HandleFunc("/api/qa/add", qaHandler.AddQuestion).Methods("POST")

	// 显示启动信息
	log.Println("🤖 QA Robot 问答机器人")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if cfg.IsGeminiEnabled() {
		log.Printf("✅ Gemini AI 已启用")
		log.Printf("   模型: %s", cfg.Gemini.Model)
	} else {
		log.Println("⚠️  Gemini AI 未启用，将使用本地问答库")
		log.Println("   提示：在 config.yaml 中配置 gemini.api_key 以启用 AI 功能")
	}

	log.Printf("🚀 服务启动在 http://localhost%s", cfg.GetServerPort())
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	log.Fatal(http.ListenAndServe(cfg.GetServerPort(), router))
}
