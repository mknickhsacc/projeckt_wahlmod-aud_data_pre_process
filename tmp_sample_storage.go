package main

import (
	"fmt"
	"os"
	"strconv"
)

const storage_path = "./tmp_storage"

func storage_add(mel_buf, aud_buf []byte, label string, num int) *sample_t {

	_, err := os.Stat(storage_path)
	if err != nil {
		os.Mkdir(storage_path, 0777)
	}
	_, err = os.Stat(storage_path)
	if err != nil {panic("Can't access/create " + storage_path)}

	dir, err := os.ReadDir(storage_path)
	if err != nil {panic("Can't read " + storage_path)}
	higest_num := 0
	for _, dir := range dir {
		if !dir.IsDir() {
			continue
		}
		num, err := strconv.Atoi(dir.Name())
		if err != nil {
			panic("storage_add: dir name is not a number " + storage_path + "/" + dir.Name())
		}
		if num > higest_num {
			higest_num = num
		}
	}

	samp_path := storage_path + "/" + fmt.Sprintf("%04d", higest_num+1)

	err = os.Mkdir(samp_path, 0777)
	if err != nil {panic("Can't create " + samp_path)}

	err = os.WriteFile(samp_path+"/aud_buf", aud_buf, 0660)
	if err != nil {panic("Can't write aud_buf " + samp_path + "/aud_buf")}
	err = os.WriteFile(samp_path+"/mel_buf", mel_buf, 0660)
	if err != nil {panic("Can't write aud_mel " + samp_path + "/aud_mel")}

	return &sample_t{
		number: num,
		label:  label,
		path:   samp_path,
		tmp_store: true,
	}
}

func del_storage() {
	_ = os.RemoveAll(storage_path)
}
