
# My Task

A simple todo command line application made using Go and Cobra.


To Simply Start

## Generate executable file ##

`go build -o mytask`

## Get help from available commands ##

`./mytask -h`

Generates all available commands to perform task operations like add,complete,remove,list

## Example ##

To add a task with priority

`./mytask add "Complete an assignment" -p low`

To list all tasks

`./mytask list -a`
