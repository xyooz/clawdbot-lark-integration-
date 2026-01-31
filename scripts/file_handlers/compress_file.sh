#!/bin/bash
# File compression script

file_path="$1"
echo "Compressing file: $file_path"
echo "This is a placeholder for file compression functionality"

# Actual compression logic would go here
# For example:
# if [[ -d "$file_path" ]]; then
#   tar -czf "${file_path}.tar.gz" "$file_path"
#   echo "Directory compressed to ${file_path}.tar.gz"
# elif [[ -f "$file_path" ]]; then
#   gzip "$file_path"
#   echo "File compressed to $file_path.gz"
# else
#   echo "Cannot compress: $file_path does not exist"
# fi

echo "File: $(basename "$file_path")"
echo "Size: $(du -h "$file_path" | cut -f1)"