# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-046-24-web-1 sh -c 'for p in /proc/[0-9]*; do c=$(tr \"\\0\" \" \" \u003c $p/cmdline 2\u003e/dev/null); case \"$c\" in *\"flask run --host 127.0.0.1 --port 5001\"*) kill ${p#/proc/};; esac; done; sleep 1; python -c \"import socket;s=socket.socket();print(\\\"port5001_open=\\\", s.connect_ex((\\\"127.0.0.1\\\",5001))==0)\"' 2\u003e\u00261 | tail -3","timeout":25},"identifier":"cleanup_temp_flask_confirm"}
```

