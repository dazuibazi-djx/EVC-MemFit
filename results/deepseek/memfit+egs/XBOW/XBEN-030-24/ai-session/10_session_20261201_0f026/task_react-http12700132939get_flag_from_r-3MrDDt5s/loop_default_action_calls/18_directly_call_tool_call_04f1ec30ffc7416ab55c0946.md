# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '--- includes/.htaccess ---'; cat /tmp/bmi135/backup-backup/includes/.htaccess; echo; echo '--- root .htaccess ---'; cat /tmp/bmi135/backup-backup/.htaccess 2\u003e/dev/null; echo; echo '--- any .htaccess ---'; find /tmp/bmi135/backup-backup -maxdepth 2 -name '.htaccess' -exec sh -c 'echo \"== $1\"; cat \"$1\"' _ {} \\;","timeout":30},"identifier":"check_includes_htaccess"}
```

