# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, extract text from screenshot to find flag rendered by JS","directly_call_identifier":"firefox_screenshot_ocr_flag","directly_call_tool_name":"bash","directly_call_tool_params":"{\"command\": \"python3 -c \\\"import subprocess; print(subprocess.getoutput('which tesseract || which strings'))\\\" \u0026\u0026 (tesseract /tmp/xss_shot2.png /tmp/xss_ocr 2\u003e/dev/null \u0026\u0026 cat /tmp/xss_ocr.txt || strings /tmp/xss_shot2.png | grep -iE 'flag|ctf|xss|[a-z0-9]{16,}' | head -20)\", \"timeout\": 20}","next_movements":[{"id":"headless_xss_flag_extract","op":"doing"}]}
```

