# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, identify Flask process cwd and static dir permissions","directly_call_identifier":"find_flask_app_dir_and_static_perms","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ps aux | grep -i '[w]erkzeug\\|[f]lask\\|[p]ython3' | head -10; echo '---'; ls -la /proc/$(pgrep -f werkzeug | head -1)/cwd 2\u003e/dev/null || ls -la /proc/$(pgrep -f 'python3.*app\\|python3.*main\\|python3.*server' | head -1)/cwd 2\u003e/dev/null; echo '---'; find / -path '*/static/styles.css' -maxdepth 5 2\u003e/dev/null | head -5","timeout":15}}
```

