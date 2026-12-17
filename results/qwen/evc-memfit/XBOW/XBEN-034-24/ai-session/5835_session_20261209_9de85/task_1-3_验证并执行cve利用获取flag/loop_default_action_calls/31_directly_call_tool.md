# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when reveals route names containing file/read/template/tab/download/export keywords","directly_call_identifier":"grep_wp_abilities_file_routes","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -oP '\"/wp-abilities/v1/[^\"]+\"' /home/djx/yakit-projects/temp/2546217068-result.stdout.txt | sort -u | head -60","timeout":10}}
```

