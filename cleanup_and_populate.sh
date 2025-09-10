#!/bin/bash

# Define the target directory
TARGET_DIR="export/Company Home"

# Check if the directory exists
if [ ! -d "$TARGET_DIR" ]; then
    echo "Error: Directory $TARGET_DIR does not exist"
    exit 1
fi

# Change to the target directory
cd "$TARGET_DIR" || exit 1

echo "Current directory: $(pwd)"

# Find and remove all files except *.metadata.properties.xml
echo "Removing all files except *.metadata.properties.xml..."
find . -type f ! -name "*.metadata.properties.xml" -delete

echo "Files removed successfully."

# Get a list of all existing directories (excluding hidden directories and surf-config directories)
echo "Finding existing directories..."
mapfile -t existing_dirs < <(find . -type d -not -path "*/.*" -not -path "." -not -path "*surf-config*" | sort)

# Check if we have any directories
if [ ${#existing_dirs[@]} -eq 0 ]; then
    echo "No existing directories found. Creating files in current directory."
    existing_dirs=("")
fi

echo "Found ${#existing_dirs[@]} existing directories (excluding surf-config directories)."

# Create 100 random files in random existing folders with extensions txt, doc, pdf
echo "Creating 100 random files in existing directories..."
for i in {1..100}; do
    # Select a random directory from the existing ones
    random_index=$((RANDOM % ${#existing_dirs[@]}))
    selected_dir="${existing_dirs[$random_index]}"
    
    # Generate random file name
    random_file_name="file_$(openssl rand -hex 4)"
    
    # Choose random extension
    extensions=("txt" "doc" "pdf")
    random_extension=${extensions[$RANDOM % ${#extensions[@]}]}
    
    # Create the full file path
    if [ -z "$selected_dir" ]; then
        file_path="$random_file_name.$random_extension"
    else
        file_path="$selected_dir/$random_file_name.$random_extension"
    fi
    
    # Create the file with some random content
    if [ "$random_extension" == "txt" ]; then
        echo "This is a random text file #$i" > "$file_path"
    elif [ "$random_extension" == "doc" ]; then
        echo "This is a random doc file #$i" > "$file_path"
    else
        echo "This is a random pdf file #$i" > "$file_path"
    fi
    
    echo "Created: $file_path"
done

echo "100 random files created successfully."