package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
)

//This file loads a bunch of audio files and mel spectrogram's
//It preprocesses them and exports them so they can be feed to python / TensorFlow aan
//Preprocessing currently means checking where verrauschte version is missing and mix the unverrauschte
//audio files with wasser rauschen files

// all the labels we want the llm to recognize
var labels []string

// all persons that spoke the audio sampels
var personen []string

// Do we want to load verrauscht samples
var load_verrauscht = true
var load_unverrauscht = true

// Byte size of one sample in the audio file lin24
// So here sample really means one audio sample and not one ann sample
var audio_sample_size_bytes = 3

// Stores all the samples that get exported for aan training
var ds *data_store_t = nil

func main() {

	data_source_dir := flag.String("data_source_dir", "./data", "dir to get the data from")
	data_export_dir := flag.String("data_export_dir", "./data", "dir to export all data to, so it can be imported again")
	tf_export_dir := flag.String("tf_export_dir", "./export_tf", "dir to export training data to")
	tf_val_dir := flag.String("tf_val_dir", "./export_val", "dir to export validating data to")

	flag.Parse()

	//If we generated audio/mel files while preprocessing data they are stored in a tmp storage until export
	//Before we do anything clean up this tmp storage
	del_storage()

	//labels = []string{"an", "aus", "warm", "kalt", "wasser", "other"}
	labels = []string{"an", "aus", "warm", "kalt", "wasser"}
	//personen = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}
	personen = []string{"1", "2", "3", "4", "5", "6", "7", "8"}

	slices.Sort(labels)
	slices.Sort(personen)

	//Load all the audio files into ds as *sample_from_person_t
	ds = (&data_store_t{}).init_person(*data_source_dir)

	//Load all the wasser rauschen samples into their own data store as *sample_t
	ds_wasser_rauschen := (&data_store_t{}).init_base(*data_source_dir+"/wasser_rauschen", "wasser")

	//Iterate all imported data from ds
	for _, person := range personen {
		for _, label := range labels {
			for i := range 1000 {

				//Iterate all samples from person with label
				//If nil is returned that was the last sample
				samp := ds.get_person_sample(person, label, false, i)
				if samp == nil {
					break
				}
				//Check if there is also a verrauscht sample for this unverrauscht sample
				samp_verrauscht := ds.get_person_sample(person, label, true, i)
				if samp_verrauscht == nil {
					//Found a sample with no matching verrauscht sample
					//Create a verrauscht sample by mixing the unverrauscht sample with some random wasser_rauschen sample
					wasser_sample := ds_wasser_rauschen.get_random_element()
					new_samp := &sample_from_person_t{
						sample_t:   *samp.mix(wasser_sample, samp.label, i),
						person:     samp.person,
						verrauscht: true,
					}

					ds.add(new_samp)

					println("Mixing ", person, label, i)
				}

			}
		}
	}

	//Export the ds with the newly generated data
	ds.export_generated(*data_export_dir)

	//Now we load all or other labeled samples
	labels = []string{"other"}
	for _, person := range personen {
		//For each person we load 3 verrauscht and 3 unverrauscht samples
		if load_verrauscht {
			ds.load_person_samples(*data_export_dir+"/"+person+"/other.v", 3)
		}
		if load_unverrauscht {
			ds.load_person_samples(*data_export_dir+"/"+person+"/other.unv", 3)
		}
	}
	//We load all the random other samples
	ds.load_base_sample(*data_source_dir+"/other", "other", 107)
	//We load all the wasser_rauschen samples as other samples
	ds.load_base_sample(*data_source_dir+"/wasser_rauschen", "other", 24)

	ds.print_info()

	labels = []string{"an", "aus", "warm", "kalt", "wasser", "other"}
	slices.Sort(labels)

	//Make all labels hold the same amount of samples
	//Delete samples that are too much from the ds
	ds.make_label_cnt_equal()

	ds.export_tf(*tf_export_dir)

	personen = []string{"9"}
	ds_val := (&data_store_t{}).init_person(*data_source_dir)
	ds_val.export_tf(*tf_val_dir)

	println("break here")

}

// Source (name modified)
func copy_file(src, dst string) error {
	// Open the source file
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	// Create the destination file
	destinationFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destinationFile.Close()

	// Copy the content
	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	// Flush file metadata to disk
	err = destinationFile.Sync()
	if err != nil {
		return fmt.Errorf("failed to sync destination file: %w", err)
	}

	return nil
}
