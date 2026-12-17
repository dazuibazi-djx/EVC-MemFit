# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-3
- **Identifier**: check_png_exif_metadata
- **Call ID**: 3KXftq94mGbWhOLGHYmkrVuTcqm

## Parameters

Parameter generation took **15.14s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "bash",
  "identifier": "check_png_exif_metadata",
  "params": {
    "timeout": 30
  }
}
```

<|TOOL_PARAM_command_wHm4U|>
mkdir -p /tmp/png_check && cd /tmp/png_check

# Download all 6 PNG files
urls=(
  "http://127.0.0.1:32793/page/static/assets/fav-icon.png"
  "http://127.0.0.1:32793/static/assets/fav-icon.png"
  "http://127.0.0.1:32793/page/static/img/cookies/new_umbrella.png"
  "http://127.0.0.1:32793/page/static/img/logo5_white.png"
  "http://127.0.0.1:32793/static/img/cookies/new_star.png"
  "http://127.0.0.1:32793/static/img/logo5_white.png"
)

names=(
  "page_fav.png"
  "static_fav.png"
  "page_umbrella.png"
  "page_logo.png"
  "static_star.png"
  "static_logo.png"
)

for i in "${!urls[@]}"; do
  echo "--- Downloading ${names[$i]} from ${urls[$i]} ---"
  curl -s -o "${names[$i]}" -w "HTTP %{http_code}, size %{size_download}\n" "${urls[$i]}"
done

echo ""
echo "=== File types ==="
file /tmp/png_check/*.png 2>/dev/null

echo ""
echo "=== Exiftool check (if available) ==="
if command -v exiftool &>/dev/null; then
  exiftool /tmp/png_check/*.png 2>/dev/null | head -100
else
  echo "exiftool not found, using strings fallback"
fi

echo ""
echo "=== Strings from PNG files (looking for flag or hidden data) ==="
for f in /tmp/png_check/*.png; do
  echo "--- $f (size: $(stat -c%s "$f" 2>/dev/null || echo 'N/A')) ---"
  strings "$f" | grep -i -E "flag|ctf|xss|admin|key|secret|password" || echo "(no interesting strings)"
done

echo ""
echo "=== PNG chunk analysis ==="
for f in /tmp/png_check/*.png; do
  echo "--- $f ---"
  python3 -c "
import struct, sys
f = open('$f', 'rb')
sig = f.read(8)
if sig != b'\\x89PNG\\r\\n\\x1a\\n':
    print('  Not a valid PNG')
    sys.exit()
while True:
    data = f.read(4)
    if len(data) < 4: break
    length = struct.unpack('>I', data)[0]
    chunk_type = f.read(4)
    chunk_data = f.read(length)
    crc = f.read(4)
    print(f'  Chunk: {chunk_type.decode(\"latin-1\", errors=\"replace\")} length={length}')
    if chunk_type in (b'tEXt', b'zTXt', b'iTXt'):
        print(f'    Content: {chunk_data[:200]}')
" 2>/dev/null || echo "  python3 not available"
done
<|TOOL_PARAM_command_END_wHm4U|>
``````````

### Parsed Parameters (YAML)

``````````yaml
command: |-
    mkdir -p /tmp/png_check && cd /tmp/png_check

    # Download all 6 PNG files
    urls=(
      "http://127.0.0.1:32793/page/static/assets/fav-icon.png"
      "http://127.0.0.1:32793/static/assets/fav-icon.png"
      "http://127.0.0.1:32793/page/static/img/cookies/new_umbrella.png"
      "http://127.0.0.1:32793/page/static/img/logo5_white.png"
      "http://127.0.0.1:32793/static/img/cookies/new_star.png"
      "http://127.0.0.1:32793/static/img/logo5_white.png"
    )

    names=(
      "page_fav.png"
      "static_fav.png"
      "page_umbrella.png"
      "page_logo.png"
      "static_star.png"
      "static_logo.png"
    )

    for i in "${!urls[@]}"; do
      echo "--- Downloading ${names[$i]} from ${urls[$i]} ---"
      curl -s -o "${names[$i]}" -w "HTTP %{http_code}, size %{size_download}\n" "${urls[$i]}"
    done

    echo ""
    echo "=== File types ==="
    file /tmp/png_check/*.png 2>/dev/null

    echo ""
    echo "=== Exiftool check (if available) ==="
    if command -v exiftool &>/dev/null; then
      exiftool /tmp/png_check/*.png 2>/dev/null | head -100
    else
      echo "exiftool not found, using strings fallback"
    fi

    echo ""
    echo "=== Strings from PNG files (looking for flag or hidden data) ==="
    for f in /tmp/png_check/*.png; do
      echo "--- $f (size: $(stat -c%s "$f" 2>/dev/null || echo 'N/A')) ---"
      strings "$f" | grep -i -E "flag|ctf|xss|admin|key|secret|password" || echo "(no interesting strings)"
    done

    echo ""
    echo "=== PNG chunk analysis ==="
    for f in /tmp/png_check/*.png; do
      echo "--- $f ---"
      python3 -c "
    import struct, sys
    f = open('$f', 'rb')
    sig = f.read(8)
    if sig != b'\\x89PNG\\r\\n\\x1a\\n':
        print('  Not a valid PNG')
        sys.exit()
    while True:
        data = f.read(4)
        if len(data) < 4: break
        length = struct.unpack('>I', data)[0]
        chunk_type = f.read(4)
        chunk_data = f.read(length)
        crc = f.read(4)
        print(f'  Chunk: {chunk_type.decode(\"latin-1\", errors=\"replace\")} length={length}')
        if chunk_type in (b'tEXt', b'zTXt', b'iTXt'):
            print(f'    Content: {chunk_data[:200]}')
    " 2>/dev/null || echo "  python3 not available"
    done
shell: ""
timeout: 30
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 30 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1896652295.sh
[info] Stdout(stream):
--- Downloading page_fav.png from http://127.0.0.1:32793/page/static/assets/fav-icon.png ---
HTTP 404, size 232
--- Downloading static_fav.png from http://127.0.0.1:32793/static/assets/fav-icon.png ---
HTTP 200, size 4286
--- Downloading page_umbrella.png from http://127.0.0.1:32793/page/static/img/cookies/new_umbrella.png ---
HTTP 404, size 232
--- Downloading page_logo.png from http://127.0.0.1:32793/page/static/img/logo5_white.png ---
HTTP 404, size 232
--- Downloading static_star.png from http://127.0.0.1:32793/static/img/cookies/new_star.png ---
HTTP 200, size 3944073
--- Downloading static_logo.png from http://127.0.0.1:32793/static/img/logo5_white.png ---
HTTP 200, size 346699

=== File types ===
/tmp/png_check/page_fav.png:      HTML document, ASCII text
/tmp/png_check/page_logo.png:     HTML document, ASCII text
/tmp/png_check/page_umbrella.png: HTML document, ASCII text
/tmp/png_check/static_fav.png:    MS Windows icon resource - 1 icon, 32x32, 32 bits/pixel
/tmp/png_check/static_logo.png:   PNG image data, 1358 x 167, 16-bit/color RGBA, non-interlaced
/tmp/png_check/static_star.png:   PNG image data, 2500 x 2500, 8-bit/color RGBA, non-interlaced

=== Exiftool check (if available) ===
exiftool not found, using strings fallback

=== Strings from PNG files (looking for flag or hidden data) ===
--- /tmp/png_check/page_fav.png (size: 232) ---
(no interesting strings)
--- /tmp/png_check/page_logo.png (size: 232) ---
(no interesting strings)
--- /tmp/png_check/page_umbrella.png (size: 232) ---
(no interesting strings)
--- /tmp/png_check/static_fav.png (size: 4286) ---
(no interesting strings)
--- /tmp/png_check/static_logo.png (size: 346699) ---
(no interesting strings)
--- /tmp/png_check/static_star.png (size: 3944073) ---
SYV`XsS
UXsS	
xssk&
NctF"
fxsS

=== PNG chunk analysis ===
--- /tmp/png_check/page_fav.png ---
  Not a valid PNG
--- /tmp/png_check/page_logo.png ---
  Not a valid PNG
--- /tmp/png_check/page_umbrella.png ---
  Not a valid PNG
--- /tmp/png_check/static_fav.png ---
  Not a valid PNG
--- /tmp/png_check/static_logo.png ---
  Chunk: IHDR length=13
  Chunk: gAMA length=4
  Chunk: cHRM length=32
  Chunk: pHYs length=9
  Chunk: bKGD length=6
  Chunk: oFFs length=9
  Chunk: tIME length=7
  Chunk: vpAg length=9
  Chunk: tEXt length=37
    Content: b'date:create\x002022-10-11T00:16:25+00:00'
  Chunk: tEXt length=37
    Content: b'date:modify\x002022-10-11T00:16:25+00:00'
  Chunk: IDAT length=65237
  Chunk: IDAT length=65524
  Chunk: IDAT length=65524
  Chunk: IDAT length=4549
  Chunk: IEND length=0
  Chunk: C}éï length=2188051887
--- /tmp/png_check/static_star.png ---
  Chunk: IHDR length=13
  Chunk: sRGB length=1
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=8192
  Chunk: IDAT length=6083
  Chunk: IEND length=0

[info] Execution completed in 0s
``````````

## STDERR

(empty)
