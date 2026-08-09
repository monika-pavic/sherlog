#!/bin/bash


## Das ding als go datei in /cmd/notification-clint.go

SOCK="/tmp/sherlog.sock"

while true; do
  nc -U "$SOCK" | while IFS='|' read -r title message icon; do
    notify-send -a sherlog -i "$icon" "$title" "$message"
  done

  sleep 1
done