# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect at least one answer to show different response (success/flag) vs the standard Failed! message","directly_call_identifier":"batch_game_answers_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32822","concurrent":5,"keyword":"flag","query-params":"name={{VALUE}}","regexp-match":"(?i)(flag|ctf|congrat|success|winner|win)","timeout":10}}
```

