package promised_http

import (
	"net/http"

	"github.com/wAIfu-DEV/promised"
)

type Client struct {
	HttpClient http.Client
}

func (c *Client) Do(req *http.Request) *promised.Promise[*http.Response] {
	promise := promised.New(func(resolve func(value *http.Response), reject func(err error)) {
		response, err := c.HttpClient.Do(req)
		if err != nil {
			reject(err)
			return
		}
		resolve(response)
	})
	return promise
}
