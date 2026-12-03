// submit-app submits a BV-BRC Homology (BLAST) job from a params.json file.
//
// Why this exists: the Go CLI (bvbrc-cli 2.0.18) has no appserv-start-app,
// and its p3-submit-BLAST only accepts the databases BV-BRC, REFSEQ,
// Plasmids and Phages. This program sends params.json to BV-BRC unchanged,
// so any database BV-BRC accepts (e.g. "bacteria-archaea") can be used.
//
// Build (once, inside the bvbrc_go_env conda environment):
//
//	go mod init submitapp
//	go get github.com/BV-BRC/BV-BRC-Go-SDK/v2@v2.0.18
//	go build -o submit-app .
//
// Run (log in first with p3-login):
//
//	./submit-app params.json
//
// It prints the BV-BRC task ID. Check progress with p3-job-status.
//
// params.json fields used in our tests:
//
//	input_fasta_file         workspace path of the query FASTA
//	db_precomputed_database  e.g. "bacteria-archaea"
//	output_path              workspace folder for results
//	output_file              name of the result folder
//
// Based on "Example: Submit a Job" in
// https://github.com/BV-BRC/BV-BRC-Go-SDK
package main

import (
	"encoding/json" // reads params.json
	"fmt"           // prints messages
	"os"            // reads the file and sets the exit code

	"github.com/BV-BRC/BV-BRC-Go-SDK/v2/appservice" // submits jobs
	"github.com/BV-BRC/BV-BRC-Go-SDK/v2/auth"       // finds the login token
)

func main() {
	// Step 1: read the params.json file named on the command line.
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Step 2: turn the JSON text into key/value pairs.
	// The values are passed to BV-BRC as they are; nothing is checked here.
	var params map[string]interface{}
	if err := json.Unmarshal(data, &params); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Step 3: get the BV-BRC login token. The SDK looks in this order:
	// the P3_AUTH_TOKEN or KB_AUTH_TOKEN environment variable,
	// then the file ~/.patric_token (written by p3-login).
	token, err := auth.GetToken()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Step 4: submit the job.
	// "Homology" is BV-BRC's name for the BLAST service. To submit a
	// different service, change this name and use that service's params.
	app := appservice.New(appservice.WithToken(token))
	task, err := app.StartApp2("Homology", params, appservice.StartParams{})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Step 5: print the task ID (save it to check status later).
	fmt.Println(task.GetID())
}
