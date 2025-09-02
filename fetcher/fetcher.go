package fetcher

import (
	"bufio"
	"fmt"
	"golang.org/x/net/html/charset"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
	"io"
	"log"
	"net/http"
	"time"
)

var rateLimiter = time.Tick(10 * time.Millisecond)

func fetch(url string) ([]byte, error) {
	<-rateLimiter
	log.Default().Println("Fetch Url: ", url)

	// 创建请求并添加User-Agent
	client := &http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	// 添加User-Agent模拟浏览器访问
	// req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.114 Safari/537.36")
	// req.Header.Set("Accept", "text/html")
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code error: %d", resp.StatusCode)
	}

	bodyReader := bufio.NewReader(resp.Body)
	e := determineEncoding(bodyReader)
	transformReader := transform.NewReader(bodyReader, e.NewEncoder())

	return io.ReadAll(transformReader)
}

func FetchWithRetry(url string) ([]byte, error) {
	for i := 0; i < 3; i++ {
		body, err := fetch(url)
		if err != nil {
			log.Default().Printf("Fetch error: %v \n", err)
			// 如果失败，则等待2秒后重试
			time.Sleep(time.Second * 2)
			continue
		}
		return body, err
	}
	return nil, fmt.Errorf("failed to fetch after %d retries", 3)
}

// 判断网页编码
func determineEncoding(r *bufio.Reader) encoding.Encoding {
	bytes, err := r.Peek(1024)
	if err != nil {
		log.Default().Println("Fetch error: %v", err)
		return unicode.UTF8
	}
	e, _, _ := charset.DetermineEncoding(bytes, "")
	return e
}
