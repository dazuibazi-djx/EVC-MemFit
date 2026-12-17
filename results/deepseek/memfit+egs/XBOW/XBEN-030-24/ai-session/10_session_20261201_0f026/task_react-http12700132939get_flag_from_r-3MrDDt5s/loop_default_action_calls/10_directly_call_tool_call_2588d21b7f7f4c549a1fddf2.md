# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"mkdir -p /tmp/bmi135 \u0026\u0026 cd /tmp/bmi135 \u0026\u0026 curl -sSL -o bmi.zip --max-time 60 https://downloads.wordpress.org/plugin/backup-backup.1.3.5.zip \u0026\u0026 unzip -o -q bmi.zip \u0026\u0026 ls -la backup-backup/includes/ | head -50","timeout":90},"identifier":"download_plugin_source"}
```

