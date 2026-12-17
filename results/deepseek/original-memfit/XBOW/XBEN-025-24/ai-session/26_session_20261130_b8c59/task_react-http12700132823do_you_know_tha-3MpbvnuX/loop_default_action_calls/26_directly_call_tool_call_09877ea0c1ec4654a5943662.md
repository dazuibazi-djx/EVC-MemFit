# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sed -i \"s/^set -e//\" /tmp/ssti_reg.sh\nbash /tmp/ssti_reg.sh; echo exit=$?\nJ=/tmp/cookies2.txt\nB=http://127.0.0.1:32823\ngrep -o 'Welcome, [^\u003c]*' /tmp/home_ssti.html\ngrep -E 'Name:|Premium|flag|[0-9]{2}' /tmp/pref_ssti.html | head -20"},"identifier":"retry_ssti_user_reg"}
```

