package config

import (
	"net"
	"strconv"
)

const fallbackPortCount = 5

// AddressCandidates 保留配置端口优先，并在端口被临时占用时提供少量连续备用端口。
func AddressCandidates(address string) []string {
	host, rawPort, err := net.SplitHostPort(address)
	if err != nil {
		return []string{address}
	}
	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return []string{address}
	}
	result := make([]string, 0, fallbackPortCount)
	for offset := 0; offset < fallbackPortCount; offset++ {
		result = append(result, net.JoinHostPort(host, strconv.Itoa(port+offset)))
	}
	return result
}
