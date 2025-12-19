package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/configs"
)

func main() {
	var (
		headless bool
		binPath  string // 浏览器二进制文件路径
		port     string
		baseURL  string // 服务器基础URL
	)
	flag.BoolVar(&headless, "headless", true, "是否无头模式")
	flag.StringVar(&binPath, "bin", "", "浏览器二进制文件路径")
	flag.StringVar(&port, "port", ":18060", "端口")
	flag.StringVar(&baseURL, "baseurl", "", "服务器基础URL，用于生成完整的二维码URL")
	flag.Parse()

	if len(binPath) == 0 {
		binPath = os.Getenv("ROD_BROWSER_BIN")
	}

	configs.InitHeadless(headless)
	configs.SetBinPath(binPath)

	// 初始化服务
	xiaohongshuService := NewXiaohongshuService()

	// 从环境变量获取baseURL（如果命令行参数未指定）
	if baseURL == "" {
		baseURL = os.Getenv("XHS_MCP_BASEURL")
	}

	// 如果仍未指定baseURL，则使用默认的localhost地址
	if baseURL == "" {
		// 从port提取端口号，默认端口为18060
		portNumber := "18060"
		if len(port) > 1 {
			portNumber = port[1:]
		}
		baseURL = fmt.Sprintf("http://localhost:%s", portNumber)
	}

	// 保存baseURL到配置中
	configs.SetBaseURL(baseURL)

	// 创建并启动应用服务器
	appServer := NewAppServer(xiaohongshuService, baseURL)
	if err := appServer.Start(port); err != nil {
		logrus.Fatalf("failed to run server: %v", err)
	}
}
