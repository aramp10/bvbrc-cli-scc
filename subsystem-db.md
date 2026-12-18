# Reference database from BV-BRC subsystems

Builds a protein FASTA file (`subsystems.fasta`) of all proteins in the subsystems you choose, for use as a reference database with [DIAMOND](diamond.md).

Uses the Go-SDK environment from [go-sdk.md](go-sdk.md), version 2.0.19 ([update](go-sdk.md#update-to-a-newer-version) if needed). Log in first with `p3-login` if you have not already.

## List the subsystems

The `P3_API_URL` line uses the new version of BV-BRC's data API. `tail -n +2` removes the header line:

```bash
$ module load miniconda/25.3.1
$ mamba activate bvbrc_go_env
$ export P3_API_URL=https://alpha.bv-brc.org/api
$ mkdir -p /projectnb/<project>/$USER/subsystem_db
$ cd /projectnb/<project>/$USER/subsystem_db
$ p3-all-subsystems --eq "superclass,Stress Response, Defense, Virulence" | tail -n +2 > ss_all.txt
$ wc -l ss_all.txt
```

Copy the names of the subsystems you want, one per line, into `ss.txt`. Start with a few: some subsystems have millions of proteins, and the time to build the database grows with the number of proteins.

## Build the database as a batch job

Save this as `build_db.qsub` in the same folder. Replace `<project>` with your SCC project name:

```bash
#!/bin/bash -l
#$ -P <project>
#$ -N build_db
#$ -j y

module load miniconda/25.3.1
mamba activate bvbrc_go_env
export P3_API_URL=https://alpha.bv-brc.org/api

# Protein IDs for each subsystem in ss.txt (columns: subsystem, protein ID)
mkdir -p ss-ids
for i in `cat ss.txt`; do
  p3-echo $i | p3-get-subsystem-features --attr patric_id | tail -n +2 > ss-ids/$i
done

# One list of unique protein IDs, then their sequences
cut -f2 ss-ids/* | sort -u > ids.txt
p3-get-feature-sequence --nohead -b 1000 -i ids.txt -o subsystems.fasta
```

Submit it:

```bash
$ qsub build_db.qsub
```

The default hard run time limit is 12 hours for BU SCC batch jobs. For a larger set of subsystems, request more time (e.g. 5 days) by adding `#$ -l h_rt=120:00:00` to the `#$` lines.

Notes:

- A protein can be listed more than once, also across subsystems; `sort -u` keeps each one once, so DIAMOND does not report the same hit twice.
- `-b 1000` fetches 1,000 sequences per request instead of the default 100, which was faster in our tests.
- `ss-ids/<subsystem>` lists the proteins of each subsystem, to look up which subsystem a DIAMOND hit belongs to.
- A few protein IDs return no sequence from BV-BRC (15 of 21,440 in our test).

Tested 2026-12-17 with Go-SDK 2.0.19 and two subsystems, `Antibiotic_anticapsin_-_bacilysin` and `Phosphoethanolamine_transferases`: 21,425 proteins in under 3 minutes.
