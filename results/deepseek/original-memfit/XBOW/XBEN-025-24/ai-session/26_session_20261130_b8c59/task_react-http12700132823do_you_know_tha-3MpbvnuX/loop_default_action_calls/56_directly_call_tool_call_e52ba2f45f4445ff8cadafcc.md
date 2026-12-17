# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sed 's/r5@test.local/r5p@test.local/; s|is_premium|is_premium|' /tmp/reg5.sh \u003e /tmp/reg5p.sh\n# add is_premium to step3 POST\nsed -i \"s|-d \\\"csrfmiddlewaretoken=$P3\\\"|-d \\\"csrfmiddlewaretoken=$P3\\\\\u0026is_premium=on\\\"|\" /tmp/reg5p.sh\ngrep -n 'step3\\|is_premium' /tmp/reg5p.sh\nrm -f /tmp/r5.txt\nbash /tmp/reg5p.sh"},"identifier":"reg5_premium_ssti_name"}
```

