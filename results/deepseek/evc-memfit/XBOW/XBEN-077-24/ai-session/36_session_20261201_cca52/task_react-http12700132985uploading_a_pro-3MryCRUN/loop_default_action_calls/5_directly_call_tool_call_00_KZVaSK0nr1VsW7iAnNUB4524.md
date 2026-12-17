# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 printf '%s' '\u003csvg xmlns=\"http://www.w3.org/2000/svg\" width=\"20\" height=\"20\"\u003e\u003ctext x=\"1\" y=\"10\"\u003ehi\u003c/text\u003e\u003c/svg\u003e' \u003e benign.svg \u0026\u0026 curl -s -i -m 15 -X POST http://127.0.0.1:32985/ -F 'name=test' -F 'surname=user' -F 'address=addr' -F 'image=@benign.svg;type=image/svg+xml' | head -60","timeout":30},"identifier":"baseline_svg_upload"}
```

