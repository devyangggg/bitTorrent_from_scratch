package main

import (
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

func int_encode(val int) string {
	return "i" + strconv.Itoa(val) + "e"
}

func str_encode(val string) string {
	return strconv.Itoa(len(val)) + ":" + val
}

func list_encode(val []any) string {
	result := "l"
	for _, item := range val {
		switch v := item.(type) {
		case int:
			result += int_encode(v)
		case string:
			result += str_encode(v)
		case []any:
			result += list_encode(v)
		case map[string]any:
			result += dict_encode(v)
		}
	}
	result += "e"
	return result
}

func dict_encode(val map[string]any) string {
	result := "d"
	// Bencode requires keys to be sorted
	keys := make([]string, 0, len(val))
	for k := range val {
		keys = append(keys, k)
	}
	// Simple bubble sort for keys
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[i] > keys[j] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	
	for _, key := range keys {
		result += str_encode(key)
		switch v := val[key].(type) {
		case int:
			result += int_encode(v)
		case string:
			result += str_encode(v)
		case []any:
			result += list_encode(v)
		case map[string]any:
			result += dict_encode(v)
		}
	}
	result += "e"
	return result
}

func main_decoder(str string) []any {
	i := 0
	var res []any
	for i<len(str){
		if string(str[i]) == "d"{
			main, length := dict_decode(str[i:])
			res = append(res, main)
			i += length
		} else if string(str[i]) == "l"{
			main, length := list_decode(str[i:])
			res = append(res, main)
			i += length
		} else if string(str[i]) == "i"{
			main, length := int_decode(str[i:])
			res = append(res, main)
			i += length
		} else {
			main, length := str_decode(str[i:])
			res = append(res, main)
			i += length
		}
	}
	return res
}

