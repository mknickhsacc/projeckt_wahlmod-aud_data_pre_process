package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"
)

//This file is used to interact with an esp32 running a program to convert audio data into a mel spectrum
//Used to get the mel spectrum for audio data

func aud_to_mel(aud_buf []byte) ([]byte, error) {

	wait_for_api_ready(5)

	//Send or audio buffer to the api
	_, err := http.Post("http://192.168.4.1/upload", "egal", bytes.NewReader(aud_buf))
	if err != nil {
		return nil, errors.New("Can't post to http://192.168.4.1/upload " + err.Error())
	}

	//Wait for our audio buf to be processed to a mel spectrum
	wait_for_api_ready(5)

	//Download the mel spectrum
	resp, err := http.Get("http://192.168.4.1/mel_buf")
	if err != nil {
		return nil, errors.New("Can't get http://192.168.4.1/mel_buf")
	}

	//Read the downloaded mel spec to a buf and return it
	mel_buf, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, errors.New("Can't read from http://192.168.4.1/mel_buf")
	}

	return mel_buf, nil
}

//Waits for the esp32 to be ready to start processing another audio file
//Will fetch the status api timeout_cnt times returns when api returns true or timeout is reached
func wait_for_api_ready(timeout_cnt int) {
	first_try := true
	for range timeout_cnt {
		if !first_try {
			println("Optimize wait time of sample.wait_for_api_read")
		}
		if is_api_ready() {
			return
		}
		time.Sleep(500 * time.Millisecond)
		first_try = false
	}
	panic("Waiting for http://192.168.4.1/status TIMED OUT")
}

func is_api_ready() bool {
	resp, err := http.Get("http://192.168.4.1/status")
	if err != nil {
		panic("Can't access http://192.168.4.1/status " + err.Error())
	}
	defer resp.Body.Close()
	by_ans, err := io.ReadAll(resp.Body)
	if err != nil {
		panic("Can't read from http://192.168.4.1/status " + err.Error())
	}

	if string(by_ans) == "false" {
		return false
	}
	return true
}
