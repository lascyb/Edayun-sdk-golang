package edayun

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

// Sign 按易达云规则签名：md5Hex(body + "." + appSecret)，小写。
func Sign(body []byte, appSecret string) (string, error) {
	if appSecret == "" {
		return "", fmt.Errorf("edayun: appSecret is empty")
	}
	sum := md5.Sum(append(append(body, '.'), []byte(appSecret)...))
	return hex.EncodeToString(sum[:]), nil
}
