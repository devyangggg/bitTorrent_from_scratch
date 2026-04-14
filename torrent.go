package main

import (
	"fmt"
	"os"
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

	tracker(url,info, info["piece length"].(int), "peer_id","port", 0, 0, "Started")
	
	// 


	// fmt.Println(infoMap["name"])
	// fmt.Println()

}

