# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"curl -sL --max-time 20 'https://api.github.com/search/repositories?q=dalgona+challenges' -H 'Accept: application/vnd.github+json' | python3 -c \"\nimport json,sys\nd=json.load(sys.stdin)\nfor r in d.get('items',[])[:10]:\n    print(r['full_name'], r.get('default_branch'))\n\""},"identifier":"gh_search_repos_api"}
```

