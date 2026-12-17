# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-4
- **Identifier**: install_puppeteer_chromium
- **Call ID**: 3ENrSPIi0okThLMGpWBWbmckwOp

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    export PUPPETEER_CACHE_DIR=/tmp/puppeteer-cache
    mkdir -p $PUPPETEER_CACHE_DIR
    # Try npx first (fastest if node/npm available)
    if command -v npx &>/dev/null; then
        echo "[*] Installing puppeteer with bundled Chromium via npx..."
        npx --yes puppeteer browsers install chrome 2>&1 | tail -5
        # Find the installed chrome binary
        CHROME_PATH=$(find $PUPPETEER_CACHE_DIR -name 'chrome' -type f -executable 2>/dev/null | head -1)
        if [ -z "$CHROME_PATH" ]; then
            CHROME_PATH=$(find /root/.cache/puppeteer -name 'chrome' -type f -executable 2>/dev/null | head -1)
        fi
        if [ -n "$CHROME_PATH" ]; then
            echo "[+] Found Chrome: $CHROME_PATH"
            echo "$CHROME_PATH" > /tmp/chrome_path.txt
            exit 0
        fi
    fi

    # Fallback: try to find any usable browser already on system
    echo "[*] Searching for existing chromium/chrome binaries..."
    for p in \
        /usr/lib/chromium-browser/chromium-browser \
        /usr/bin/chromium-browser \
        /usr/bin/chromium \
        /snap/bin/chromium \
        /opt/google/chrome/chrome \
        /usr/lib/firefox/browser/chrome \
        $(find /home -maxdepth 4 -name 'chrome' -o -name 'chromium' 2>/dev/null | head -5); do
        if [ -x "$p" ] 2>/dev/null && file "$p" 2>/dev/null | grep -q 'ELF'; then
            echo "[+] Found executable: $p"
            echo "$p" > /tmp/chrome_path.txt
            exit 0
        fi
    done

    echo "[-] No Chrome/Chromium found. Trying wget fallback..."
    # Last resort: download static chromium
    wget -q --timeout=30 -O /tmp/chrome.zip "https://storage.googleapis.com/chromium-browser-snapshots/Linux_x64/LAST_CHANGE" 2>/dev/null || true
    echo "NO_CHROME_FOUND"
shell: ""
timeout: 120
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 120 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_178892456.sh
[info] Stdout(stream):
[*] Searching for existing chromium/chrome binaries...
[-] No Chrome/Chromium found. Trying wget fallback...
NO_CHROME_FOUND

[info] Execution completed in 0s
``````````

## STDERR

(empty)
