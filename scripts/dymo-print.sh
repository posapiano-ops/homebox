#!/bin/sh

# Homebox -> CUPS -> DYMO LabelWriter 450 Turbo

WIDTH="${1:-}"
HEIGHT="${2:-}"
FILE="${3:-}"
PRINTER_HOST="${4:-dymo-gateway}"
PRINTER_PORT="${5:-1631}"

if [ -z "$WIDTH" ] || [ -z "$HEIGHT" ] || [ -z "$FILE" ]; then
    echo "Errore: parametri mancanti (Width Height FileName)"
    exit 1
fi

case "$WIDTH:$HEIGHT" in
    *[!0-9:]*)
        echo "Errore: dimensioni non numeriche: $WIDTH x $HEIGHT"
        exit 1
        ;;
esac

if [ "$HEIGHT" -eq 0 ] || [ "$WIDTH" -eq 0 ]; then
    echo "Errore: dimensioni non valide"
    exit 1
fi

# Validazione host CUPS
case "$PRINTER_HOST" in
    ""|*[!a-zA-Z0-9.-]*)
        echo "Errore: host stampante non valido"
        exit 1
        ;;
esac

# Validazione porta CUPS
case "$PRINTER_PORT" in
    ""|*[!0-9]*)
        echo "Errore: porta stampante non valida"
        exit 1
        ;;
esac

if [ "$PRINTER_PORT" -lt 1 ] || [ "$PRINTER_PORT" -gt 65535 ]; then
    echo "Errore: porta fuori intervallo"
    exit 1
fi

RATIO=$((WIDTH * 1000 / HEIGHT))

if [ "$RATIO" -ge 2580 ]; then
    QUEUE="DYMO_11355"
    PAGE="w54h144"
elif [ "$RATIO" -ge 2300 ]; then
    QUEUE="DYMO_99012"
    PAGE="w101h252"
else
    echo "Errore: formato non riconosciuto: ${WIDTH}x${HEIGHT} (rapporto ${RATIO})"
    exit 1
fi

echo "DYMO: ${WIDTH}x${HEIGHT} -> ${QUEUE} (${PAGE})"
echo "Server CUPS: ${PRINTER_HOST}:${PRINTER_PORT}"

exec lp \
    -h "${PRINTER_HOST}:${PRINTER_PORT}" \
    -d "$QUEUE" \
    -o "PageSize=$PAGE" \
    -o landscape \
    -o Resolution=300dpi \
    "$FILE"