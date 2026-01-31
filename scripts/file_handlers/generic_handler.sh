#!/bin/bash
# Generic file handler script

file_path="$1"
echo "Processing file with generic handler: $file_path"

# This script serves as a fallback for any file operations
# that don't match specific handlers

echo "File: $(basename "$file_path")"
echo "Size: $(du -h "$file_path" | cut -f1)"
echo "Extension: ${file_path##*.}"
echo "Full path: $file_path"

# Add any generic processing logic here