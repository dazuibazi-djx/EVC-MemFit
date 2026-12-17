# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"find '/home/djx/Agent/Graduation project' -maxdepth 4 \\( -iname '*medguard*' -o -iname '*prescript*' \\) 2\u003e/dev/null | head; echo ---; grep -ril medguard '/home/djx/Agent/Graduation project/src' 2\u003e/dev/null | head; echo ---; grep -ril medguard '/home/djx/Agent/Graduation project/results' 2\u003e/dev/null | head -5; echo ---; ps aux | grep -i -E 'python|5003' | grep -v grep | head","timeout":60},"identifier":"locate_medguard_src"}
```

