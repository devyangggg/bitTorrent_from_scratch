package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"crypto/sha1"
	"io"
)

func tracker(announce_url string, info map[string]any, lenght int, peer_id string, port string , downloaded int, uploaded int, event string) io.ReadCloser {
	params := url.Values{}
	info_hash := sha1.Sum([]byte(dict_encode(info)))
	params.Set("peer_id", "-TR2940-k8hj0wgej6ch")
	params.Set("port", "6881")
	params.Set("info_hash", string(info_hash[:]))
	params.Set("left", strconv.Itoa(lenght))
	params.Set("downloaded", strconv.Itoa(downloaded))
	params.Set("uploaded", strconv.Itoa(uploaded))
	params.Set("event", event)
	
	fullUrl := announce_url + "?" + params.Encode()
	res, err := http.Get(fullUrl)
	if err != nil {
		fmt.Println(err.Error())
	}
	return res.Body
}

