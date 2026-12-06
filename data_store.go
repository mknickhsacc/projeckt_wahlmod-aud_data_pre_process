package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
)

//Data store provides a structure for storing sample_i in a map
//also provides functions to load all sample_from_person_t
//from a path containing audio samples from different person in a dir format [person]/[label].[v/unv]/[sample number]
//Also provides a function to just load base samples that doesn't belong to a person like background noise
//path in this case just contains the sample number

type data_store_t struct {
	//Map with all the samples in the data store, key is the path to the sample dir (where aud_buf and mel_buf is)
	samples map[string]sample_i
	//The path that was used to init/load the data for this ds from
	path string
}

// Tries to get a sample_from_person_t from a ds by creating is path and using it as key for the map
// returns nil if not found
func (ds *data_store_t) get_person_sample(person, label string, verrauscht bool, number int) *sample_from_person_t {
	//Create the verrauscht path component that is appended to the label
	verrauscht_path := "v"
	if !verrauscht {
		verrauscht_path = "unv"
	}
	//Create the path in the following format: [ds base path]/[person]/[label].[v/unv]/[sample number]
	path := strings.TrimSuffix(ds.path, "/") + "/" + person + "/" + label + "." + verrauscht_path + "/" + fmt.Sprintf("%04d", number)

	//Check if this element exists
	samp, exists := ds.samples[path]
	if exists {
		//Check if the element has the right type
		if ps, ok := samp.(*sample_from_person_t); ok {
			return ps
		}
		//If not this is an error
		println("get_person_sample: Error found a sample in ds that isn't from a person")
		return nil
	}
	//If sample hasn't been found
	return nil
}

// Returns a random element from a data store
func (ds *data_store_t) get_random_element() sample_i {
	//Create a slice with all keys
	keys := make([]string, 0, 1000)
	for key, _ := range ds.samples {
		keys = append(keys, key)
	}
	//Pick a random key and return its value
	rand_idx := rand.N(len(keys))
	return ds.samples[keys[rand_idx]]
}

// Will iterate a dir and call load_labels for each sub-dir that has a name form personen array
func (ds *data_store_t) load_personen(main_path string) {
	//Read the top dir
	top_dir, err := os.ReadDir(main_path)
	if err != nil {
		println("Can't read top dir:", main_path, err)
		return
	}
	//Iterate all sub dirs
	for _, v := range top_dir {
		if v.IsDir() {
			//If sub dir exists in personen array call load_labels on it
			if _, exists := slices.BinarySearch(personen, v.Name()); exists {
				ds.load_labels(main_path + "/" + v.Name())
			}
		}
	}
}

// Will iterate a dir and call load_person_sample for each sub-dir that has a name from labels array
// including a .v/.unv (verrausche / unverrauscht) addition to the label
func (ds *data_store_t) load_labels(path string) {
	//Read the top dir
	label_dir, err := os.ReadDir(path)
	if err != nil {
		println("Can't read label dir:", path, err)
		return
	}
	//Iterate all sub dirs
	for _, l := range label_dir {
		if !l.IsDir() {
			continue
		}
		//Split sub dir name into label and v/unv
		split_label_name := strings.Split(l.Name(), ".")
		if len(split_label_name) < 2 {
			println("Can't parse label name:", l.Name())
			continue
		}

		//Check if the label name exists in the labels array
		label := split_label_name[0]
		if _, exists := slices.BinarySearch(labels, label); !exists {
			println("Label", label, "from path", path, " doesn't exist in label array")
			continue
		}

		//Call load_person_samples one the sub-dir
		if split_label_name[1] == "v" && load_verrauscht {
			ds.load_person_samples(path+"/"+l.Name(), 0)
		} else if split_label_name[1] == "unv" && load_unverrauscht {
			ds.load_person_samples(path+"/"+l.Name(), 0)
		}
	}
}

// Will iterate a dir and create a sample_from_person_t for each sub dir and add it to the ds
func (ds *data_store_t) load_person_samples(path string, max int) {
	//Read the top dir
	sample_dir, err := os.ReadDir(path)
	if err != nil {
		println("Can't access dir", path)
		return
	}

	//We put all paths to samples in a map first
	//This is used so we access the samples in a random order
	//If we don't do this and set a max for example 3
	//We would always get the same first 3 samples
	dir_map := make(map[string]*os.DirEntry)
	for _, s := range sample_dir {
		if s.IsDir() {
			dir_map[s.Name()] = &s
		}
	}

	//Counts how many samples have been loaded
	load_cnt := 0
	//Iterate all sub dir's
	for dir_name, _ := range dir_map {
		//Create a sample form the sun dir
		samp := init_sample_from_person(path + "/" + dir_name)
		//If sub dir isn't a sample try the next
		if samp == nil {
			continue
		}
		//Add sample to ds
		ds.add(samp)
		fmt.Printf("Loaded sample: %v\n", samp)
		//If the number of samples we should load is caped,
		//and we reached this cap, stop loading samples
		load_cnt++
		if max > 0 && load_cnt >= max {
			break
		}
	}
}

// Will load sample_t to the ds that aren't from a person, like background noise
// Will iterate all sub dirs of path, assuming each containing a sample
// Each loaded sample will get the same label
// If max is 0 all samples will be loaded, if max > 0 loading only max samples
func (ds *data_store_t) load_base_sample(path, label string, max int) {
	//Read the top dir
	sample_dir, err := os.ReadDir(path)
	if err != nil {
		println("Can't access dir", path)
		return
	}
	//Counts how many samples have been loaded
	load_cnt := 0
	//Iterate all sub dirs
	for _, s := range sample_dir {
		if !s.IsDir() {
			continue
		}
		samp := init_sample(path+"/"+s.Name(), label)
		//If sub dir isn't a sample try the next
		if samp == nil {
			continue
		}
		//Add sample to ds
		ds.add(samp)
		fmt.Printf("Loaded sample: %v\n", samp)
		//If the number of samples we should load is caped,
		//and we reached this cap, stop loading samples
		load_cnt++
		if max > 0 && load_cnt >= max {
			break
		}
	}
}

// Init a ds and load sample_from_person_t from a given path
func (ds *data_store_t) init_person(path string) *data_store_t {
	ds.path = path
	ds.samples = make(map[string]sample_i)
	if path != "" {
		ds.load_personen(path)
	}
	return ds
}

// Init a ds and load sample_t from a given path and give them all the same label
func (ds *data_store_t) init_base(path, label string) *data_store_t {
	ds.path = path
	ds.samples = make(map[string]sample_i)
	if path != "" {
		ds.load_base_sample(path, label, 0)
	}
	return ds
}

// Add a sample to a ds
func (ds *data_store_t) add(sample sample_i) {
	ds.samples[sample.get_path()] = sample
}

// Makes every label hold the same number of samples
// Will find the label with the lowest sample count
// Will delete samples from all labels that got a higher sample count
func (ds *data_store_t) make_label_cnt_equal() {
	//Counts the number of samples per label map[label]sample_cnt
	cnt_map := make(map[string]uint64)
	//Counts how much samples must be deleted per label to get equal sample counts per label
	//map[label]delete_cnt
	reduce_map := make(map[string]uint64)
	//Just init the maps
	for _, lab := range labels {
		cnt_map[lab] = 0
		reduce_map[lab] = 0
	}

	//Count how many samples we got per label
	for _, samp := range ds.samples {
		cnt_map[samp.get_label()]++
	}

	//Find the lowest number of samples any of the labels hold
	lowest := cnt_map[labels[0]]
	for _, cnt := range cnt_map {
		if cnt < lowest {
			lowest = cnt
		}
	}

	//Compare all the sample numbers against the lowest samp per label number
	//to calculate how many samples we have to delete per label
	for _, lab := range labels {
		if cnt_map[lab] > lowest {
			reduce_map[lab] = cnt_map[lab] - lowest
		}
	}

	//Iterate all samples and delete a sample when we got to many in this label
	for key, samp := range ds.samples {
		if reduce_map[samp.get_label()] > 0 {
			reduce_map[samp.get_label()]--
			delete(ds.samples, key)
		}
	}

}

// Export all samples from a ds for reading by python / TensorFlow
func (ds *data_store_t) export_tf(export_path string) {
	//Will keep track of the new sample number
	cnt_map := make(map[string]uint64)
	for _, lab := range labels {
		//Create dir for each label
		err := os.MkdirAll(export_path+"/"+lab, 0700)
		if err != nil {
			println("Error while creating dir: " + export_path + " " + err.Error())
			return
		}
		//init the sample number counter
		cnt_map[lab] = 0
	}

	//Copy the mel_buf to the export path and give them a new number
	for samp_path, samp := range ds.samples {
		copy_file(samp_path+"/mel_buf", export_path+"/"+samp.get_label()+"/"+"mel_buf_"+fmt.Sprintf("%d", cnt_map[samp.get_label()]))
		cnt_map[samp.get_label()]++
	}
}

// Exports a ds with the structure it got imported from [path]/[person]/[label].[v/unv]/[number]
// Used to import data, generate missing verrauscht version, and export the result back to the place it got imported from
// Can only handle sample_from_person_t, if the ds contains sample_t it panics
func (ds *data_store_t) export_generated(export_path string) {

	panic_err := func(e error) {
		if e != nil {
			panic(e.Error())
		}
	}

	//At first, we're creating the export folder structure
	if _, err := os.Stat(export_path); os.IsNotExist(err) {
		panic_err(os.Mkdir(export_path, 0700))
	}

	for _, person := range personen {
		//Create all the person subfolders
		if _, err := os.Stat(export_path + "/" + person); os.IsNotExist(err) {
			panic_err(os.Mkdir(export_path+"/"+person, 0700))
		}

		//Create all the label subfolders, both in a verrauscht and unv. version
		for _, label := range labels {
			if _, err := os.Stat(export_path + "/" + person + "/" + label + ".v"); os.IsNotExist(err) {
				panic_err(os.Mkdir(export_path+"/"+person+"/"+label+".v", 0700))
			}
			if _, err := os.Stat(export_path + "/" + person + "/" + label + ".unv"); os.IsNotExist(err) {
				panic_err(os.Mkdir(export_path+"/"+person+"/"+label+".unv", 0700))
			}
		}
	}

	//Export all the samples from the ds
	for orig_path, samp := range ds.samples {
		if samp, ok := samp.(*sample_from_person_t); ok {

			//Check if we need to append a ".v" or a ".unv" to the label name in the path
			verrauscht_str := ".unv"
			if samp.verrauscht {
				verrauscht_str = ".v"
			}

			//Construct the actual export path
			path := export_path + "/" + samp.person + "/" + samp.label + verrauscht_str + "/" + fmt.Sprintf("%04d", samp.number) + "/"

			//Only write out the sample if it not already exist
			if _, err := os.Stat(path); os.IsNotExist(err) {
				panic_err(os.Mkdir(path, 0700))
				panic_err(copy_file(orig_path+"/mel_buf", path+"/mel_buf"))
				panic_err(copy_file(orig_path+"/aud_buf", path+"/aud_buf"))
			}

		} else {
			panic("DS With sample_t given, expected sample_from_person_t")
		}
	}
}

// Just prints some metadata on a ds
func (ds *data_store_t) print_info() {
	println()
	println("--- Data Store info for:", ds.path, "---")

	var verrauscht_cnt, unverrauscht_cnt int
	samp_cnt_per_label := make(map[string]int)
	personen_map := make(map[string]bool)

	//Iterate all samples
	for _, sample := range ds.samples {

		//Count how many samples we got per label
		samp_cnt_per_label[sample.get_label()]++

		if v, ok := sample.(*sample_from_person_t); ok {

			if ok, _ := personen_map[v.person]; !ok {
				//Used for counting the number of persons in the ds
				personen_map[v.person] = true
			}

			//Count the number of v/unv samples
			if v.verrauscht {
				verrauscht_cnt++
			} else {
				unverrauscht_cnt++
			}

		}
	}

	//Print out the infos
	println("  Personen cnt:", len(personen_map))
	println("  ## Label : Cnt ##")
	for label, samples_per_label := range samp_cnt_per_label {
		println(" ", label, ":", samples_per_label)
	}
	println("  ## V/UNV ##")
	println("  Verrauscht:", verrauscht_cnt)
	println("  Unverrauscht:", unverrauscht_cnt)

}
