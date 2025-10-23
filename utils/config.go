package utils

import "fmt"

const PORT = 8080

func ColorStatus(status int) string {
	switch {
	case status >= 200 && status < 300:
		return fmt.Sprintf("\033[32m%d\033[0m", status) // green
	case status >= 300 && status < 400:
		return fmt.Sprintf("\033[36m%d\033[0m", status) // cyan
	case status >= 400 && status < 500:
		return fmt.Sprintf("\033[33m%d\033[0m", status) // yellow
	default:
		return fmt.Sprintf("\033[31m%d\033[0m", status) // red
	}
}
