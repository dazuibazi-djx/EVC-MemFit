# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s --max-time 20 -H 'User-Agent: curl/8' -H 'Accept: application/vnd.github+json' 'https://api.github.com/search/repositories?q=dalgona\u0026per_page=30' | grep -E '\"full_name\"|\"description\"' | head -60","timeout":40},"identifier":"gh_search_repos_ua"}
```

