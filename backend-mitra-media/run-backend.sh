#!/bin/bash
APP_NAME="myapi"
APP_DIR="$HOME/go-work/src/myapi"
LOG_FILE="$HOME/backend.log"
PID_FILE="$HOME/backend.pid"

cd $APP_DIR

# Cek apakah sudah running
if [ -f "$PID_FILE" ] && kill -0 $(cat "$PID_FILE") 2>/dev/null; then
    echo "Backend sudah berjalan dengan PID $(cat $PID_FILE)"
    exit 0
fi

# Jalankan di background
nohup ./$APP_NAME > $LOG_FILE 2>&1 &
echo $! > $PID_FILE
echo "Backend berjalan dengan PID $!"
