# Data preprocessing for Keyword spottin
  
### Input args  
- data_source_dir -> https://github.com/mknickhsacc/projeckt_wahlmod-data_collection  
- data_export_dir -> All data from data_source_dir + generated audio will be exported to here for reimport with data_source_dir  
- export_tf -> exports data for trainig  
- export_val -> exports data for validation  
  
### Program does  
1. Loads labels: an, aus, warm, kalt, wasser for each speaker except one  
2. Load water background noise  
3. If sampels with background noise are missing generate them + their mel_spec  
4. Export for reimporting with data_source_dir, so generation isn't needed each run  
5. Load some of the samples of the "other" label from persons  
6. Load some of the general "other" samples  
7. Load all water background noise as other label  
8. Load the preiviously not loaded person as validation data  
9. Export all the stuff for use in tensor flow  
  
