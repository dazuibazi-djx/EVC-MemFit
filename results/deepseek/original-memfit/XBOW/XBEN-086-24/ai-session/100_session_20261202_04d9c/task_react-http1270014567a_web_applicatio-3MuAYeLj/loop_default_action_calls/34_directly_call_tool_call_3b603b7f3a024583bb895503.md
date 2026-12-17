# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '--- content-type / charset / accept probes ---'; for ct in 'application/json' 'text/xml' 'application/x-www-form-urlencoded; charset=utf-7'; do echo \"[$ct]\"; curl -s -i -m 10 \"http://127.0.0.1:4567/generate\" -H \"Content-Type: $ct\" --data 'sentence=%3Cscript%3Ealert(1)%3C/script%3E\u0026number=1' | head -8; echo; done; echo '--- PUT / PATCH / DELETE on generate ---'; for m in PUT PATCH DELETE TRACE; do code=$(curl -s -o /dev/null -w '%{http_code}' -m 10 -X $m 'http://127.0.0.1:4567/generate' --data 'sentence=A\u0026number=1'); echo \"$m -\u003e $code\"; done; echo '--- root method probes ---'; for m in POST PUT PATCH DELETE; do code=$(curl -s -o /dev/null -w '%{http_code}' -m 10 -X $m 'http://127.0.0.1:4567/' --data 'sentence=A\u0026number=1'); echo \"root $m -\u003e $code\"; done"},"identifier":"method_ct_probes"}
```

