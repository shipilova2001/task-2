package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"time"
)

var (
	timeout int  = 15
	help    bool = false
)

const HELP_MESSAGE = `
hedgedcurl - это CLI утилита многопоточного curl'a с хеджированием \n
Использование: hedgedcurl [options...] <url>
	-t, --timeout <data>		Устанавливает таймаут для всех HTTP запросов в секундах. Значение по умолчанию 15сек.
	-h, --help					Выводит справку по использованию утилиты.
`

func init() {
	flag.IntVar(&timeout, "t", 15, "timeout")
	flag.IntVar(&timeout, "timeout", 15, "timeout")
	flag.BoolVar(&help, "h", false, "help")
	flag.BoolVar(&help, "help", false, "help")
}

// HTTP статус-код и заголовки ответа
type Resp struct {
	status string
	proto  string
	header http.Header
	body   string //[]byte
}

func fetch(url string, ctx context.Context, respCh chan Resp, errCh chan error) {
	t := time.Duration(timeout) * time.Second
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		errCh <- err
		return
	}
	client := &http.Client{
		Timeout: t,
	}

	resp, err := client.Do(req)
	if err != nil {
		errCh <- err
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		errCh <- err
		return
	}

	r := Resp{
		status: resp.Status,
		header: resp.Header,
		proto:  resp.Proto,
		body:   string(body),
	}
	respCh <- r
}

func main() {
	if len(os.Args) < 2 {
		return
	}
	flag.Parse()
	urls := flag.Args()

	if help {
		fmt.Printf(HELP_MESSAGE)
		return
	}

	// создаем контекст, также для контроля выполнения запроса
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	respCh := make(chan Resp, len(urls))
	errCh := make(chan error, len(urls))

	for _, url := range urls {
		go fetch(url, ctx, respCh, errCh)
	}

	select {
	case r := <-respCh:
		fmt.Println(r)
		return
	case err := <-errCh:
		var netErr net.Error
		switch {
		case errors.As(err, &netErr) && netErr.Timeout():
			fmt.Println(netErr)
			os.Exit(228)
		default:
			fmt.Println(netErr)
			os.Exit(500)
		}
		return
	}
}
