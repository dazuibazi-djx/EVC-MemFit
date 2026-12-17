# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, find any response with size != 755 in the batch result file","directly_call_identifier":"grep_batch_results_non755","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -v 'Size: 755 bytes' /home/djx/yakit-projects/temp/1056284290-result.stdout.txt | grep 'Size:' | head -20","timeout":10}}
```

