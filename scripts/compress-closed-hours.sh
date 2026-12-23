#!/bin/sh
set -eu

data_dir=${1:?usage: compress-closed-hours.sh DATA_DIR}
current_hour=$(date -u +date=%Y-%m-%d/hour=%H)

# The delay leaves time for the recorder to close the previous hour's file.
find "$data_dir" -name 'hfp-*.tsv' -mmin +5 -not -path "*/$current_hour/*" |
while IFS= read -r file; do
	nice gzip -c "$file" >"$file.gz.partial"
	sync "$file.gz.partial"
	mv "$file.gz.partial" "$file.gz"
	rm "$file"
done
