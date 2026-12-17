# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1,124","command":"python3 - \u003c\u003c'EOF'\nfrom itsdangerous import URLSafeTimedSerializer, BadSignature\nimport sys\ns = URLSafeTimedSerializer('secret', salt='cookie-session', serializer_kwargs={'sort_keys':True})\ntry:\n    print(s.loads('eyJ1c2VyX2lkIjoiMTAwMzIifQ.aw4jeg.MvtsTWiFNVFDnNzBZ8MtRNuNB7Q'))\nexcept Exception as e:\n    print('ERR', type(e).__name__, e)\nEOF\nflask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoiMTAwMzIifQ.aw4jeg.MvtsTWiFNVFDnNzBZ8MtRNuNB7Q' --wordlist /tmp/wl_test.txt --old 2\u003e\u00261 | tail -2","timeout":20},"identifier":"test_itsdangerous_params"}
```

