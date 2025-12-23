#!/bin/bash

echo "========================================"
echo "QA Robot API 测试脚本"
echo "========================================"
echo ""

# 服务器地址
SERVER="http://localhost:8080"

echo "1. 测试健康检查..."
curl -s $SERVER/api/health | jq '.'
echo -e "\n"

echo "2. 获取所有问题..."
curl -s $SERVER/api/qa/questions | jq '.'
echo -e "\n"

echo "3. 测试问答 - '你好'..."
curl -s -X POST $SERVER/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"你好"}' | jq '.'
echo -e "\n"

echo "4. 测试问答 - '你叫什么名字'..."
curl -s -X POST $SERVER/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"你叫什么名字"}' | jq '.'
echo -e "\n"

echo "5. 测试问答 - '你能做什么'..."
curl -s -X POST $SERVER/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"你能做什么"}' | jq '.'
echo -e "\n"

echo "6. 添加新问题..."
curl -s -X POST $SERVER/api/qa/add \
  -H "Content-Type: application/json" \
  -d '{"question":"Go语言是什么？","answer":"Go是Google开发的一种静态类型、编译型编程语言，具有高效、简洁、并发性强等特点。","keywords":["go","golang","语言"]}' | jq '.'
echo -e "\n"

echo "7. 测试新添加的问题..."
curl -s -X POST $SERVER/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"Go语言是什么"}' | jq '.'
echo -e "\n"

echo "8. 测试关键词匹配 - 'golang'..."
curl -s -X POST $SERVER/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"请问golang是什么"}' | jq '.'
echo -e "\n"

echo "9. 测试未知问题..."
curl -s -X POST $SERVER/api/qa/ask \
  -H "Content-Type: application/json" \
  -d '{"question":"这是一个不存在的问题"}' | jq '.'
echo -e "\n"

echo "========================================"
echo "测试完成！"
echo "========================================"

