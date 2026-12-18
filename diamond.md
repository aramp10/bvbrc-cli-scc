# DIAMOND on the SCC

[DIAMOND](https://github.com/bbuchfink/diamond) `blastp` searches protein sequences against a protein reference database, much faster than BLAST. Install the newest version with conda.

## Install (once)

```bash
$ module load miniconda/25.3.1
$ mamba create -n diamond_env -c conda-forge -c bioconda diamond=2.2.9 -y
$ mamba activate diamond_env
$ diamond version
```

## Run DIAMOND as a batch job

Save this as `diamond.qsub` in the folder with your reference FASTA (`subsystems.fasta`, see [subsystem-db.md](subsystem-db.md)) and your query proteins (`proteins.faa`). Replace `<project>` with your SCC project name:

```bash
#!/bin/bash -l
#$ -P <project>
#$ -N diamond
#$ -pe omp 4
#$ -j y

module load miniconda/25.3.1
mamba activate diamond_env

diamond makedb --in subsystems.fasta -d subsystems --threads $NSLOTS
diamond blastp -q proteins.faa -d subsystems -o diamond_out.tsv --threads $NSLOTS --tmpdir $TMPDIR \
  --very-sensitive --evalue 1e-05 --max-target-seqs 10 \
  --outfmt 6 qseqid sseqid pident length mismatch gapopen qstart qend sstart send evalue bitscore qlen slen
```

Submit it:

```bash
$ qsub diamond.qsub
```

### Options

| Option | DIAMOND default | Value used | Why |
|---|---|---|---|
| `--evalue` | 0.001 | `1e-05` | Same as BV-BRC's BLAST jobs |
| `--max-target-seqs` | 25 | `10` | Same as BV-BRC's BLAST jobs |
| `--outfmt 6` | 12 columns, `qseqid` to `bitscore` | the 12 columns plus `qlen slen` | Same 14 columns as BV-BRC's `blast_out.txt` |
| `--very-sensitive` | default mode | very sensitive | Finds more of BV-BRC's BLAST hits than the default mode (see Tested) |
| `--threads` | all cores of the node | `$NSLOTS` | Uses only the cores requested with `-pe omp` |
| `--tmpdir` | the output folder | `$TMPDIR` | Temporary files go to the compute node's local disk, which is faster than project space and is deleted when the job ends |

For a description of all options, run `diamond blastp` without arguments, or see the DIAMOND wiki: [Command line options](https://github.com/bbuchfink/diamond/wiki/3.-Command-line-options).

E-values depend on the database size: on a small reference database, the same `--evalue` cutoff keeps weaker hits than on BV-BRC's full database.

Tested 2026-12-17 with DIAMOND 2.2.9: 500 proteins searched against the 3,702 proteins that BV-BRC's BLAST had hit for them. BLAST found hits for 423 of the 500; DIAMOND's default mode found 393, `--very-sensitive` found 422.
