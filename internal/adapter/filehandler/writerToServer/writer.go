package writerToServer

import (
	"bytes"
	"fmt"
	"net/http"
	"time"
)

type PostWriter struct {
	Endpoint string
	Client   *http.Client
}

func NewPostWriter(url string) *PostWriter {
	return &PostWriter{
		Endpoint: url,
		Client: &http.Client{
			Timeout: 5 * time.Second, //проверка что связь с сервером есть
		},
	}
}

func (w *PostWriter) Write(data []byte) error {
	req, err := http.NewRequest(
		"POST",
		w.Endpoint,
		bytes.NewReader(data),
	)
	if err != nil {
		return err
	}

	resp, err := w.Client.Do(req) //операция не может длиться более 5 секунд
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	return nil
}
