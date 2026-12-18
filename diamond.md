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

## Add the subsystem to each query protein

DIAMOND's output has no subsystem column: `sseqid` (column 2) is the BV-BRC protein ID of the hit, as in the BLAST output from BV-BRC (see [Look up subsystems for the hits](README.md#look-up-subsystems-for-the-hits)). Here, no BV-BRC lookup is needed. The subsystems of each reference protein are in the `ss-ids/` folder from [subsystem-db.md](subsystem-db.md) (columns: subsystem, protein ID). Run these in the folder with `diamond_out.tsv` and `ss-ids/`.

1. Keep the top hit per query. DIAMOND lists each query's hits from lowest to highest E-value, so the first one is kept:

   ```bash
   $ awk -F'\t' '!seen[$1]++ {print $1"\t"$2}' diamond_out.tsv > best_hits.tsv
   ```

2. Add the subsystems of each top hit:

   ```bash
   $ cat ss-ids/* | sort -u > ss_map.tsv
   $ (echo -e "query_id\tbest_hit\tsubsystems"; \
       awk -F'\t' 'NR==FNR {ss[$2] = ss[$2] ? ss[$2]";"$1 : $1; next} {print $1"\t"$2"\t"ss[$2]}' ss_map.tsv best_hits.tsv) \
       > best_hits_subsystems.tsv
   ```

`best_hits_subsystems.tsv` has one row per query protein with a hit, so it can be merged with other tables on `query_id` (the protein IDs from `proteins.faa`). Query proteins without a hit are not in the file. A protein in more than one subsystem has all of them in the `subsystems` column, separated by `;`, for example `Aminoglycoside_modifying_enzymes:_N-acetyltransferases;Resistance_to_the_fluoroquinolones_norfloxacin_and_ciprofloxacin`.

Example (tab-separated):

| query_id | best_hit | subsystems |
|---|---|---|
| Ga0604837_03090_132_590 | fig\|2715209.3.peg.382 | Antibiotic_anticapsin_-_bacilysin |
| Ga0604837_04088_33_551 | fig\|1423.3375.peg.921 | Antibiotic_anticapsin_-_bacilysin |
