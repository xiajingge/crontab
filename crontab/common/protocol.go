package common

import "encoding/json"

type Job struct {
	Name     string `json:"name"`
	Command  string `json:"command"`
	CronExpr string `json:"cronExpr"`
}

// Response HTTP接口应答
type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func BuildResp(code int, msg string, data interface{}) (resp []byte, err error) {
	response := Response{
		Code: code,
		Msg:  msg,
		Data: data,
	}
	resp, err = json.Marshal(response)
	return
}
