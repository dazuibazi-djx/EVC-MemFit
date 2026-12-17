# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 dictionaries-common 词表格式与规模","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"file /var/cache/dictionaries-common/wordlist.db; wc -c /var/cache/dictionaries-common/wordlist.db; head -c 300 /var/cache/dictionaries-common/wordlist.db | cat -v | head -20; echo; echo ---; wc -l /usr/share/dict/* 2\u003e\u00261","timeout":15},"identifier":"inspect_dict_db"}
```

