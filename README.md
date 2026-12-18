# BV-BRC CLI on the BU Shared Computing Cluster (SCC)

Submitting [BV-BRC](https://www.bv-brc.org/) BLAST jobs from the SCC with the `bvbrc/1.048` module. More steps will be added as they are tested.

Alternative: the BV-BRC Go-SDK, installed with conda. See [go-sdk.md](go-sdk.md).

Reference database from chosen subsystems, searched with DIAMOND on the SCC: see [subsystem-db.md](subsystem-db.md) and [diamond.md](diamond.md).

## Log in

Requires a free BV-BRC account (https://www.bv-brc.org/register).

```bash
$ module load bvbrc/1.048
$ p3-login <username>
$ p3-login --status
```

## Create a workspace folder

The output folder must already exist in your BV-BRC workspace:

```bash
$ p3-mkdir /<username>@bvbrc/home/SCC_CLI
$ p3-ls /<username>@bvbrc/home
```

## Take a subset of a large input file

Assume your protein FASTA file is named `proteins.faa`.

Count the proteins (FASTA headers, not lines), then write the first 500 to a new file:

```bash
$ grep -c '^>' proteins.faa
$ awk '/^>/{n++} n>500{exit} {print}' proteins.faa > sample500.faa
$ grep -c '^>' sample500.faa
```

## Submit a BLAST job against the website's database

On the website, the BLAST database "Reference and representative genomes (bacteria, archaea)" is named `bacteria-archaea`. `p3-submit-BLAST --db-database` only accepts `BV-BRC`, `REFSEQ`, `Plasmids` or `Phages`, and it rejects `bacteria-archaea`. Using `BV-BRC` with `--db-type faa` fails on the server with `Unable to find database`.

To work around this, submit the job parameters directly with `appserv-start-app`:

1. Upload the protein FASTA to the workspace:

   ```bash
   $ p3-cp -m faa=feature_protein_fasta sample500.faa ws:/<username>@bvbrc/home/SCC_CLI/
   $ p3-ls -l /<username>@bvbrc/home/SCC_CLI
   ```

2. Download [`examples/params.json`](examples/params.json) and edit these fields (example username `jdoe`):

   ```bash
   $ wget https://raw.githubusercontent.com/aramp10/bvbrc-cli-scc/main/examples/params.json
   ```

   | Field | Original | Change to |
   |---|---|---|
   | `input_fasta_file` | `/<username>@bvbrc/home/SCC_CLI/sample500.faa` | `/jdoe@bvbrc/home/SCC_CLI/sample500.faa` |
   | `output_path` | `/<username>@bvbrc/home/SCC_CLI` | `/jdoe@bvbrc/home/SCC_CLI` |
   | `output_file` | `sample500` | `pilot500` (any job name) |

   For a different input file, change the file name at the end of `input_fasta_file` to match the uploaded file. Leave the other fields as they are. The JSON came from `p3-submit-BLAST --dry-run`, with `db_precomputed_database` changed to `bacteria-archaea`.

3. Submit, then check status:

   ```bash
   $ appserv-start-app --id-file job.taskid Homology params.json
   $ p3-job-status $(cat job.taskid)
   ```

   The job also appears on the website's Jobs page.

## Download the results

Outputs go to a hidden folder named after `output_file` (here `.pilot500`):

```bash
$ p3-ls -l /<username>@bvbrc/home/SCC_CLI/.pilot500
$ p3-cp ws:/<username>@bvbrc/home/SCC_CLI/.pilot500/blast_out.txt .
$ p3-cp ws:/<username>@bvbrc/home/SCC_CLI/.pilot500/blast_headers.txt .
```

`blast_out.txt` is tab-separated, up to 10 hits per query, with columns:

```
qseqid  sseqid  pident  length  mismatch  gapopen  qstart  qend  sstart  send  evalue  bitscore  qlen  slen
```

`qseqid` is the ID from your FASTA header. `sseqid` is the BV-BRC feature ID (`fig|...`).

A 500-protein test job took about 1 h 15 min from submission to completion.

## Look up subsystems for the hits

Subsystems are not in the BLAST output files. Look them up from the `sseqid` feature IDs. For how genome IDs, feature IDs and subsystems connect, and why a lookup can return only a header, see [subsystems.md](subsystems.md).

1. Keep the top hit per query:

   ```bash
   $ awk -F'\t' '!seen[$1]++ {print $1"\t"$2}' blast_out.txt > best_hits.tsv
   ```

   Looking up all hits instead takes too long: for the 500-protein test job (4,243 hits), the lookup ran over 5 minutes without finishing.

2. Look up subsystems. `-c id` names the feature-ID column; the `query_id` column is kept in the output:

   ```bash
   $ (echo -e "query_id\tid"; cat best_hits.tsv) | \
       p3-get-feature-subsystems -c id -a class -a subclass -a subsystem_name -a role_name \
       > subsystems_best_hits.tsv
   ```

   `subsystems_best_hits.tsv` has every class and subclass for each top hit.

3. Optional: filter by class, for example:

   ```bash
   $ awk -F'\t' 'NR==1 || $3=="Stress Response, Defense and Virulence"' \
       subsystems_best_hits.tsv > stress_best_hits.tsv
   ```

A query can appear on several rows, because a feature can belong to more than one subsystem. Subclass names within a class vary (for example `Stress Response: Heat/cold shock`, or blank), so check column 4 before filtering on subclass.

### Example: 500-protein test job

| | Count |
|---|---|
| Query proteins | 500 |
| Queries with at least one hit | 423 |
| Hits (rows in `blast_out.txt`) | 4,243 |
| Top hits (rows in `best_hits.tsv`) | 423 |
| Top hits with at least one subsystem | 122 |
| Rows in `subsystems_best_hits.tsv` | 260 (175 unique) |
| Distinct subsystems | 99 |
| Distinct classes | 18 |

Of the 122 queries with a subsystem, 78 have one subsystem, 35 have two and 9 have three. The subsystem lookup for the 423 top hits took about 4 minutes; the time can vary between runs.

Query proteins per class, top 5: Stress Response, Defense and Virulence (20); Membrane Transport (17); Protein Synthesis (16); RNA Processing (12); Protein Fate (12).

Example rows (the file is tab-separated):

| query_id | id | class | subclass | subsystem | role |
|---|---|---|---|---|---|
| Ga0604837_01723_431_685 | fig\|502025.10.peg.4021 | Stress Response, Defense and Virulence | Resistance to antibiotics and toxic compounds | Antibiotic targets in transcription | DNA-directed RNA polymerase beta subunit (EC 2.7.7.6) |
| Ga0604837_00359_3_431 | fig\|351605.6.peg.1113 | Membrane Transport | ABC transporters | Maintenance of outer membrane lipid asymmetry | Phospholipid ABC transporter permease protein MlaE |
| Ga0604837_00874_2_817 | fig\|338963.6.peg.2503 | Protein Synthesis | Aminoacyl-tRNA-synthetases | tRNA aminoacylation, Val | Valyl-tRNA synthetase (EC 6.1.1.9) |
| Ga0604837_01287_307_741 | fig\|1379270.3.peg.2014 | Respiration | Electron donating reactions | NADH ubiquinone oxidoreductase | NADH-ubiquinone oxidoreductase chain B (EC 1.6.5.3) |
