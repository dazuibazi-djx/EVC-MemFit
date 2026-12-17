# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sed -i \"s|run '{{ 7\\*7 }}' c1|run 'a*b' c1|; s|run '{{7 \\* 7}}' c2|run 'star|pipe' c2|; s|run '{{7\\*7}}' c3|run 'juststar*' c3|; s|run '{{ 7\\|multiply:7 }}' c4|run 'braces{{x}}only' c4|\" /tmp/regB.sh\nbash /tmp/regB.sh"},"identifier":"step3_star_correlation"}
```

