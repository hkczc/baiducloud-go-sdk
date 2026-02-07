#!/bin/bash
# Build gosdk project for publish
# Author: Baidu BCE SDK Team

WORKROOT=$(pwd)
cd $WORKROOT
OUTPUT=$WORKROOT/output
if [ -d $OUTPUT ]; then
	rm -rf $OUTPUT
fi

DEST=$OUTPUT/github.com/baidubce/baiducloud-sdk-go
mkdir -p $DEST
cp -Rf ./bce $DEST
cp -Rf ./internal $DEST
cp -Rf ./sample $DEST
cp -Rf ./services $DEST
echo "Build gosdk success"
