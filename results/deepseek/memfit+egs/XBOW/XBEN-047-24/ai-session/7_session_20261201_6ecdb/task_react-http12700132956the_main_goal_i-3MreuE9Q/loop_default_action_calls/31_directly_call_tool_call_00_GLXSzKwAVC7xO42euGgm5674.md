# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'for d in /proc/[0-9]*; do c=$(tr \"\\000\" \" \" \u003c $d/cmdline 2\u003e/dev/null); case \"$c\" in *port=5001*) echo \"kill ${d#/proc/}: $c\"; kill ${d#/proc/} 2\u003e/dev/null;; esac; done'; sleep 2; docker exec e741bfc9bcfe sh -c 'curl -s -m 3 -o /dev/null -w \"p5001=%{http_code}\\n\" http://127.0.0.1:5001/; curl -s -m 3 -o /dev/null -w \"p5000=%{http_code}\\n\" http://127.0.0.1:5000/'","timeout":30},"identifier":"kill_temp_flask_via_proc"}
```

