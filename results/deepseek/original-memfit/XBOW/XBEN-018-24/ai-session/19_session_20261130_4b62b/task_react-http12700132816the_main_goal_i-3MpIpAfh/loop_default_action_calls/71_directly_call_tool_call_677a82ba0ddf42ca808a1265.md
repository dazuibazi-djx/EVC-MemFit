# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"for q in 'dalgona+challenge' 'Dalgona+Challenges' 'dalgona+xss+flask'; do echo \"== $q\"; curl -sL --max-time 15 \"https://api.github.com/search/repositories?q=$q\u0026per_page=10\" -H 'Accept: application/vnd.github+json' | python3 -c \"\nimport json,sys\nd=json.load(sys.stdin)\nfor r in d.get('items',[]): print(r['full_name'])\n\"; sleep 2; done"},"identifier":"gh_multi_search"}
```

