#!/usr/bin/env bash

sudo apt-get update

# 1. Install dependencies for building the project
sudo apt-get install just

# 2. Install go if not already installed

GOLANG_URL="https://go.dev/dl/go1.26.5.linux-amd64.tar.gz"
GOLANG_SHA256="5c2c3b16caefa1d968a94c1daca04a7ca301a496d9b086e17ad77bb81393f053"

if  !command -v go &> /dev/null; then
    pushd /tmp
    echo "Go is not installed. Installing Go..."
    wget -qO- "${GOLANG_URL}" > go.tar.gz
    if ! echo "${GOLANG_SHA256}  go.tar.gz" | sha256sum -c - >/dev/null 2>&1; then
        echo "hash is invalid"
    else
        echo "hash verified"

    rm -rf /usr/local/go && tar -C /usr/local -xzf go.tar.gz
    echo "export PATH=$PATH:/usr/local/go/bin" >> ~/.bashrc
    source ~/.bashrc
    rm go.tar.gz
fi
    popd
fi


