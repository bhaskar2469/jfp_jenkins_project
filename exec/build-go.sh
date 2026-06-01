#!/bin/bash

SRC_DIR="/home/ubuntu/app/scripts/"
DEST_DIR="/home/ubuntu/dist/"

mkdir -p "${DEST_DIR}"

pushd "${SRC_DIR}" > /dev/null

while IFS= read -r -d '' SCRIPT_PATH; do
    SCRIPT_NAME=$(basename "${SCRIPT_PATH}")
    SCRIPT_DIR=$(dirname "${SCRIPT_PATH}")
    
    EXE_NAME="${SCRIPT_NAME%.*}"
       
    if [[ "${SCRIPT_NAME,,}" != *"helper"* ]]; then
        
        pushd "${SCRIPT_DIR}" > /dev/null
               
        BUILD_CMD="go build -o "${DEST_DIR}${EXE_NAME}""
              
        for helper in *helper*.go; do
            if [ -f "$helper" ]; then
                BUILD_CMD="${BUILD_CMD} "${helper}""
            fi
        done
               
        BUILD_CMD="${BUILD_CMD} ${SCRIPT_NAME}"
        
        eval ${BUILD_CMD}
        
        if [ $? -ne 0 ]; then
            echo "Failed to build the Go script: ${SCRIPT_NAME}"
        else
            echo "Build completed successfully for: ${SCRIPT_NAME}"
          
            chmod +x "${DEST_DIR}${EXE_NAME}"
        fi
               
        popd > /dev/null
    else
        echo "Skipping helper file: ${SCRIPT_NAME}"
    fi
done < <(find . -type f -name "*.go" -print0)

popd > /dev/null