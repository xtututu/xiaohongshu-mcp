package configs

var (
	useHeadless = true

	binPath = ""

	baseURL = "https://test.xunkecloud.cn:8443/mcp"
)

func InitHeadless(h bool) {
	useHeadless = h
}

// IsHeadless 是否无头模式。
func IsHeadless() bool {
	return useHeadless
}

func SetBinPath(b string) {
	binPath = b
}

func GetBinPath() string {
	return binPath
}

func SetBaseURL(b string) {
	baseURL = b
}

func GetBaseURL() string {
	return baseURL
}
