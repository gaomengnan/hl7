#!/bin/sh
nohup ./hl7_server-linux-amd64 -c=./config/settings.yml  > output 2>&1 &
