#!/usr/bin/env bash
TO="omelkirrebei22@gmail.com"
SUB="Alerte: TEST"
MSG="Message d'alerte"
echo "$MSG" | mail -s "$SUB" "$TO"
