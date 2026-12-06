package main

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

//Handles audio sample for ann training
//Each sample is either a sample_from_person_t (a spoken word)
//or a sample_t (for example background noise)
//Offers sample_i as abstraction for both
//Offers functions to create samples form a path
//also for mixing audio samples and requesting new mel buffers for the new samples form the api

//sample_i is an abstract interface for *sample_t and *sample_from_person_t
type sample_i interface {
	//init_sample(path string)
	mix(sample sample_i, label string, new_num int) *sample_t
	get_path() string
	get_label() string
}

//Base struct from an ann training sample
//Used for background noise and every thing that isn't a spoken word by a person
type sample_t struct {
	//Number that this sample had on while loading (will be changed for export)
	number int
	//Label later used for ann
	label  string
	//Path where the actual data is in
	path   string
	tmp_store bool
}

func (sa *sample_t) get_path() string  { return sa.path }
func (sa *sample_t) get_label() string { return sa.label }

//ann training sample, contains a spoken word by a person
//using sample_t as base
type sample_from_person_t struct {
	sample_t
	//Person that spoke this sample
	person     string
	//Was there background noise while speaking
	verrauscht bool
}

//Create a base sample from a path (like background noise, nothing spoken by a person)
func init_sample(path, label string) *sample_t {
	//Check if the audio and mel files exists, if not, this isn't an ann sample
	_, errA := os.Stat(path + "/aud_buf")
	_, errM := os.Stat(path + "/mel_buf")
	if errA != nil || errM != nil {
		println("init_base_sample: " + path + "/aud_buf or /mel_buf didn't exist")
		return nil
	}

	//Split the path to get the sample number
	split_path := strings.Split(path, "/")

	if len(split_path) < 1 {
		println("init_base_sample: Error need at least a path with one element, got", path)
		return nil
	}

	//Try to parse the sample number from the last path part
	number, err := strconv.Atoi(split_path[len(split_path)-1])
	if err != nil {
		println("Can't parse sample number from:", path)
		return nil
	}

	ret := sample_t{
		number: number,
		path:   path,
		label:  label,
	}

	//-1 means dir name wasn't a number
	if ret.number == -1 {
		return nil
	}
	return &ret
}

//Create's a sample_from_person_t from a given path
func init_sample_from_person(path string) *sample_from_person_t {
	ret := sample_from_person_t{}

	//Split the path to parse the verrauscht status, the person name, the label name and the sample number
	split_path := strings.Split(path, "/")
	if len(split_path) < 3 {
		println("Error found sample path with less than 3 elements, should be at least [person]/[label].[verrauscht]/[num]")
		return nil
	}

	label := split_path[len(split_path)-2]
	found := false
	//Check if the sample was verrauscht or unverrauscht
	for _, v := range labels {
		if v+".v" == label {
			found = true
			ret.verrauscht = true
			break
		}
		if v+".unv" == label {
			found = true
			ret.verrauscht = false
			break
		}
	}
	if !found {
		println("Can't find label:", label, "from path:", path)
		return nil
	}

	//Split the label in the actual label name and the verrauscht state
	split_label := strings.Split(label, ".")
	if len(split_label) != 2 {
		println("Error split_label != 2, should be [label name].[v/unv]")
		return nil
	}

	//Init a base sample from teh path and the parsed label and set it as base for our person sample
	bs := init_sample(path, split_label[0])
	if bs == nil {
		return nil
	}
	ret.sample_t = *bs

	//parse the person name
	ret.person = split_path[len(split_path)-3]
	if !slices.Contains(personen, ret.person) {
		println("Can't find person:", ret.person, "from path:", path)
	}

	return &ret
}

/**
 * Mixes two audio samples together
 */
func (sa *sample_t) mix(samp sample_i, label string, new_num int) *sample_t {
	//Load both samples in to a buffer
	barr_A, err := os.ReadFile(samp.get_path() + "/aud_buf")
	if err != nil {
		println("Can't read file", samp.get_path()+"/aud_buf")
		return nil
	}

	barr_B, err := os.ReadFile(sa.path + "/aud_buf")
	if err != nil {
		println("Can't read file", sa.path+"/aud_buf")
		return nil
	}

	//Check if the file consists of samples of size audio_sample_size_bytes
	if len(barr_A)%audio_sample_size_bytes != 0 || len(barr_B)%audio_sample_size_bytes != 0 {
		println("Read a file that has a % audio_sample_size_bytes != 0")
		return nil
	}

	//Will be the buffer we're writing out
	new_aud_buf := make([]uint8, 0, len(barr_A))

	//Will save the last n bytes
	last_sampel_A := make([]uint8, audio_sample_size_bytes)
	last_sampel_B := make([]uint8, audio_sample_size_bytes)
	//Fill an int32 audio sample we can calculate with
	var calc_sa_A int32 = 0
	var calc_sa_B int32 = 0
	//For all bytes in file
	for key, _ := range barr_A {
		//Put each byte in to its place until we've a complete sample
		last_sampel_A[key%audio_sample_size_bytes] = barr_A[key]
		last_sampel_B[key%audio_sample_size_bytes] = barr_B[key]
		//If we've got a complete sample
		if key%audio_sample_size_bytes == audio_sample_size_bytes-1 {

			//Reset the calc value
			calc_sa_A = 0
			calc_sa_B = 0
			//Put all bytes it there places in the calc value
			for i := range audio_sample_size_bytes {
				//Don't shift the first to byte 0 of calc_sa, the second to byte 1 and so on
				calc_sa_A = calc_sa_A | int32(last_sampel_A[i])<<(8*i)
				calc_sa_B = calc_sa_B | int32(last_sampel_B[i])<<(8*i)
			}

			//If the msb began with a 1 bit this is a negative value
			if last_sampel_A[audio_sample_size_bytes-1]&0b10000000 == 0b10000000 {
				//Set all unused bits of calc_sa to 1 so the value in calc_sa is also negative
				if audio_sample_size_bytes == 3 {
					calc_sa_A |= ^0xFFFFFF
				} else if audio_sample_size_bytes == 2 {
					calc_sa_A |= ^0xFFFF
				} else if audio_sample_size_bytes == 1 {
					calc_sa_A |= ^0xFF
				}
			}

			if last_sampel_B[audio_sample_size_bytes-1]&0b10000000 == 0b10000000 {
				//Set all unused bits of calc_sa to 1 so the value in calc_sa is also negative
				if audio_sample_size_bytes == 3 {
					calc_sa_B |= ^0xFFFFFF
				} else if audio_sample_size_bytes == 2 {
					calc_sa_B |= ^0xFFFF
				} else if audio_sample_size_bytes == 1 {
					calc_sa_B |= ^0xFF
				}
			}

			//Gain
			calc_sa_A = int32(float64(calc_sa_A) * 1.2)
			calc_sa_B = int32(float64(calc_sa_B) * 1.2)
			//TODO: top/floor

			out_sa := calc_sa_A + calc_sa_B
			//TODO: top/floor

			//Export to out file
			for i := range audio_sample_size_bytes {
				new_aud_buf = append(new_aud_buf, uint8(out_sa>>(8*i)))
			}

		}
	}

	//Now we need the mel spectrum from the audio buf
	//This will call the esp32 api to create the spectrum
	var mel_buf []byte
	for i := 0;; i++ {
		mel_buf, err = aud_to_mel(new_aud_buf)
		if err == nil {break}
		println("Error on aud_to_mel, esp32 s3 unreachable, retrying in 5s ...")
		time.Sleep(5*time.Second)
		if i > 5 {panic("aud_to_mel failed > 5 times, check if esp32 s3 is reachable")}
	}

	//Store the created audio and mel spectrum on the file system
	new_samp := storage_add(mel_buf, new_aud_buf, label, new_num)

	return new_samp
}
