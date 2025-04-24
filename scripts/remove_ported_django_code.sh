

set -e

REPO_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
AGENT_RUNTIME_DIR="${REPO_DIR}/../agent_runtime"
BACKEND_DIR="${AGENT_RUNTIME_DIR}/backend"

if [ ! -d "$AGENT_RUNTIME_DIR" ]; then
    echo "Error: agent_runtime directory not found at $AGENT_RUNTIME_DIR"
    echo "Please make sure the agent_runtime repository is cloned at the correct location."
    exit 1
fi

if [ ! -d "$BACKEND_DIR" ]; then
    echo "Error: backend directory not found at $BACKEND_DIR"
    echo "Please make sure the agent_runtime repository structure is correct."
    exit 1
fi

echo "=== Django-Go Code Removal Script ==="
echo "This script will remove all ported Django code from the agent_runtime repository."
echo "The python_agent and python_ml directories will be preserved."
echo ""
echo "Repository directory: $REPO_DIR"
echo "Agent runtime directory: $AGENT_RUNTIME_DIR"
echo "Backend directory: $BACKEND_DIR"
echo ""
echo "WARNING: This operation cannot be undone. Make sure you have committed all changes."
read -p "Do you want to continue? (y/n): " -n 1 -r
echo ""

if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Operation cancelled."
    exit 0
fi

echo ""
echo "Starting removal process..."

TOTAL_FILES=$(find "$BACKEND_DIR" -type f | wc -l)
EXCLUDED_FILES=$(find "$BACKEND_DIR/apps/python_agent" "$BACKEND_DIR/apps/python_ml" -type f 2>/dev/null | wc -l)
TO_REMOVE=$((TOTAL_FILES - EXCLUDED_FILES))

echo "Total files in backend: $TOTAL_FILES"
echo "Files in excluded directories: $EXCLUDED_FILES"
echo "Files to be removed: $TO_REMOVE"
echo ""

TEMP_FILE=$(mktemp)

find "$BACKEND_DIR" -type f \
    -not -path "*/python_agent/*" \
    -not -path "*/python_ml/*" \
    -not -path "*/\.*" > "$TEMP_FILE"

FILES_TO_REMOVE=$(wc -l < "$TEMP_FILE")
echo "Found $FILES_TO_REMOVE files to remove."

echo "Removing files..."
while IFS= read -r file; do
    echo "Removing: $file"
    rm -f "$file"
done < "$TEMP_FILE"

rm -f "$TEMP_FILE"

echo "Removing empty directories..."
find "$BACKEND_DIR" -type d -empty \
    -not -path "*/python_agent*" \
    -not -path "*/python_ml*" \
    -not -path "*/\.*" \
    -delete

echo ""
echo "Removal process completed."
echo ""
echo "Summary:"
echo "--------"
echo "Files removed: $FILES_TO_REMOVE"

REMAINING_FILES=$(find "$BACKEND_DIR" -type f | wc -l)
echo "Remaining files: $REMAINING_FILES"

echo ""
echo "The following directories have been preserved:"
echo "- $BACKEND_DIR/apps/python_agent"
echo "- $BACKEND_DIR/apps/python_ml"
echo ""
echo "Done."
