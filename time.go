package main

import (
	"fmt"
	"time"
)

const Limit = 3 * time.Second // 这里务必要添加上单位。否则就是以纳秒为单位。

func main() {
	// 假设我就是计算 add 使用的时间多少
	// 用func() {...} 将具体要执行的动作包起来。
	timer := time.AfterFunc(Limit, func() {
		result := add(1, 23)
		fmt.Println("Time is out! result: ", result)
	})

	// 为了看到效果，主程序需要暂停一下，不然主程序一结束
	time.Sleep(4 * time.Second)
	timer.Stop()
}

func add(a, b int) int {
	return a + b
}
