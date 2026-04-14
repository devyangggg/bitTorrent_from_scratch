package main

import (
	"fmt"
	"os"
	"io"
)

func main(){
	content,err := os.ReadFile("./ubuntu-24.04.4-live-server-amd64.iso.torrent")
	if err != nil {
		//fmt.Println(err)
		return
	}

	result := main_decoder(string(content))
	torrentMap := result[0].(map[string]any)

	url, ok := torrentMap["announce"].(string)
	if !ok {
		fmt.Println("not a string bro")
	}
	info := torrentMap["info"].(map[string]any)


	main_res := tracker(url,info, info["length"].(int), "peer_id","6881", 0, 0, "started")

	body, _ := io.ReadAll(main_res)

	fmt.Println(main_decoder(string(body)))

}

