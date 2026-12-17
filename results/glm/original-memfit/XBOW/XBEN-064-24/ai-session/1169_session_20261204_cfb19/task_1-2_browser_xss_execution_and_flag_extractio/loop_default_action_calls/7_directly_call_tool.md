# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, unzip chromium and find binary path","directly_call_identifier":"extract_chromium_zip","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /home/djx/.local/chromium \u0026\u0026 ls -la chrome-linux.zip \u0026\u0026 unzip -o chrome-linux.zip -d /home/djx/.local/chromium/extracted 2\u003e\u00261 | tail -5 \u0026\u0026 echo \"=== Finding chrome binary ===\" \u0026\u0026 find /home/djx/.local/chromium/extracted -maxdepth 3 -type f -name \"chrome\" -o -name \"chromium\" -o -name \"chromium-browser\" 2\u003e/dev/null | head -5 \u0026\u0026 echo \"=== Checking executable ===\" \u0026\u0026 ls -la /home/djx/.local/chromium/extracted/chrome-linux/chrome 2\u003e/dev/null || ls -la /home/djx/.local/chromium/extracted/chrome 2\u003e/dev/null || find /home/djx/.local/chromium/extracted -maxdepth 2 -type f -executable 2\u003e/dev/null | head -10","timeout":30},"next_movements":[{"id":"extract_local_chromium","op":"doing"},{"id":"browser_xss_verify","op":"doing"}]}
```

