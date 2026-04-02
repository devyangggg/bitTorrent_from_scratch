package main

import (
	"fmt"
	"strconv"
)

func int_decode(val string) (int, int){
	var res string
	var length2 int
	for i,item := range val{
		if string(item) == "e"{
			length2 = i
			break
		}
		if string(item) != "i" && string(item) != "e"{
			res += string(item)
		}
	}
	fmt.Println(res)
	
	int_res, _ := strconv.Atoi(res)
	return int_res, length2 + 1
}

func str_decode(val string) (string, int){
	i := 0
	var length int
	for i = 0;i<len(val);i++{
		if string(val[i]) == ":"{

			break
		}
	}
	length, _= strconv.Atoi(val[:i])
	i++
	fmt.Println(val[i:i+length])
	return val[i:i+length], i+length
}

func list_decode(val string) ([]any,int) {
	res := make([]any, 0)
	i := 1 
	for val[i] != 'e' {
		var val_part any
		var length int
		
		if val[i] == 'i' {
			val_part, length = int_decode(val[i:])
		} else if val[i] == 'l' {
			val_part, length = list_decode(val[i:])
		} else if val[i] == 'd' {
			val_part, length = dict_decode(val[i:])
		} else if val[i] >= '0' && val[i] <= '9' {
			val_part, length = str_decode(val[i:])
		}

		res = append(res, val_part)
		i += length
	}
	return res, i + 1 
}

func dict_decode(val string) (map[string]any, int) {
    res := make(map[string]any)
    i := 1 
    for val[i] != 'e' {
       
        key, length := str_decode(val[i:])
        i += length
        var val_part any
        var v_length int
    
        if val[i] == 'i' {
            val_part, v_length = int_decode(val[i:])
        } else if val[i] == 'l' {
            val_part, v_length = list_decode(val[i:])
        } else if val[i] == 'd' {
            val_part, v_length = dict_decode(val[i:])
        } else if val[i] >= '0' && val[i] <= '9' {
            val_part, v_length = str_decode(val[i:])
        }

        res[key] = val_part
        i += v_length
    }
    return res, i + 1
}


func main() {
	// int_decode("i23e")
	// str_decode("5:hello")
	fmt.Println(list_decode("l5:helloi42ee"))
}