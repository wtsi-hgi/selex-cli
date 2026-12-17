# SELEX CLI

The Selex CLI drives the pipeline that processes selex experiments using spacek40. 

## Highlights

- Integration with PHP server
- Output to directory if preferred
- Parallelization using wr

## Usage
```
Usage:
  selex-cli [command]

Available Commands:
  autoseedgen         Chooses the first seed returned by autoseed and then runs the batch command on the resulting batch file
  batch               Do the analysis for a determined batch file
```
```
$ selex-cli batch --batch-name nameOfBatchfile
```
```
$ selex-cli autoseedgen --batch-name nameOfBatchfile
```

### Description

The Selex CLI extracts the pipeline present in the old PHP server and drives it independently through wr. 
The CLI then outputs the files to the location the PHP expects the results to be in. 
Optionally it can also output to a given folder instead. 
The features currently supported by the pipeline include:

- Dinuc Plot
- Logogram
- Full SVG output
- PWM
- Kmer Space
- Auto Seed

### Requirements & Installation 

The CLI requires wr and itself to be in `$PATH` to run. 
The CLI will automatically start wr manager should it fail to connect to it.
It will also need the following env variables to be set:

```
SELEX_BATCH_DIR= path to directory with all the batch files
SELEX_PHP_ROOT= path to the corresponding php data directory
SELEX_SEQ_DIR= path to sequence directory
```


