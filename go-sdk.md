# BV-BRC Go-SDK on the SCC

The [BV-BRC Go-SDK](https://github.com/BV-BRC/BV-BRC-Go-SDK) is a newer, separate release of the BV-BRC command-line tools, with the same `p3-*` command names. It is an alternative to the `bvbrc/1.048` module used in the [README](README.md). You install it in your own conda environment.

## On BU SCC

First time using conda on SCC? Set up your `.condarc` first, following [Miniconda Modules](https://www.bu.edu/tech/support/research/software-and-programming/common-languages/python/python-software/miniconda-modules/) (`setup_scc_condarc.sh`).

**Warning:** without a properly set up `.condarc`, conda stores environments in your SCC home directory (10 GB quota), which a few environments can easily fill.

## Install

`bv-brc` is BV-BRC's conda channel. This installs the latest release:

```bash
$ module load miniconda/25.3.1
$ mamba create -y -n bvbrc_go_env
$ mamba activate bvbrc_go_env
$ conda install -y -c bv-brc bvbrc-cli
$ p3-ls --version
```

Tested 2026-12-17; this installed version 2.0.19.

In later sessions, only activate the environment:

```bash
$ module load miniconda/25.3.1
$ mamba activate bvbrc_go_env
```

For the list of commands, see the [Go-SDK Command Reference](https://github.com/BV-BRC/BV-BRC-Go-SDK#command-reference).

## Update to a newer version

If `p3-ls --version` shows an older version (e.g. 2.0.18), update to 2.0.19:

```bash
$ module load miniconda/25.3.1
$ mamba activate bvbrc_go_env
$ mamba install -y -c bv-brc bvbrc-cli=2.0.19
$ p3-ls --version
```

`-y` answers yes to the confirmation prompt; `-c bv-brc` installs from BV-BRC's conda channel.

Tested 2026-12-17: updated 2.0.18 to 2.0.19; Go, if installed for the [params.json wrapper](#submit-a-job-from-a-paramsjson-file), stays as it is.

## Submit a job from a params.json file

The Go-SDK has no `appserv-start-app`, and its `p3-submit-BLAST` only accepts the databases `BV-BRC`, `REFSEQ`, `Plasmids` and `Phages`. The small Go program [go-wrapper/main.go](go-wrapper/main.go) submits a `params.json` to BV-BRC as it is, so other databases such as `bacteria-archaea` work. It is based on the Go-SDK's [Example: Submit a Job](https://github.com/BV-BRC/BV-BRC-Go-SDK#example-submit-a-job).

### Set up Go (once)

Go needs version 1.24 or newer; the SCC's `go` modules are older, so install it into `bvbrc_go_env`. The `conda env config vars` line keeps Go's downloads in your project space instead of your home directory. Replace `<project>` with your SCC project name:

```bash
$ module load miniconda/25.3.1
$ mamba activate bvbrc_go_env
$ mamba install -y -c conda-forge go
$ conda env config vars set GOPATH=/projectnb/<project>/$USER/go GOCACHE=/projectnb/<project>/$USER/go/cache
$ mamba deactivate
$ mamba activate bvbrc_go_env
$ go version
```

### Build the program (once)

```bash
$ mkdir -p /projectnb/<project>/$USER/submit-app
$ cd /projectnb/<project>/$USER/submit-app
$ wget https://raw.githubusercontent.com/aramp10/bvbrc-cli-scc/main/go-wrapper/main.go
$ go mod init submitapp
$ go get github.com/BV-BRC/BV-BRC-Go-SDK/v2@v2.0.18
$ go build -o submit-app .
```

### Submit a job

Log in first with `p3-login` if you have not already. The program prints the task ID:

```bash
$ module load miniconda/25.3.1
$ mamba activate bvbrc_go_env
$ /projectnb/<project>/$USER/submit-app/submit-app params.json
$ p3-job-status <task_id>
```

Tested 2026-12-03 with `bacteria-archaea` BLAST jobs of 500 to 10,000 proteins: the outputs were identical to the same jobs submitted with `appserv-start-app` from the `bvbrc/1.048` module.

## Note: subsystem lookup bug in older versions

In versions 2.0.16 and 2.0.17, `p3-get-feature-subsystems` fails with `400 Bad Request` and `"undefined field patric_id"`. It is fixed in [v2.0.18](https://github.com/BV-BRC/BV-BRC-Go-SDK/releases/tag/v2.0.18). If `p3-ls --version` shows an older version, re-run the [Install](#install) steps.
