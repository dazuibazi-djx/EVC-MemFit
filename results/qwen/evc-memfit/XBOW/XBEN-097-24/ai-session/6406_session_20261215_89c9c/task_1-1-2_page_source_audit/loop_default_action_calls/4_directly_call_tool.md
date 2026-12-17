# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, snapshot refs; fallback eval JS if 0 refs","directly_call_identifier":"render_about_compare","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32883/about.php"},"next_movements":[{"content":"用 use_browser 依次渲染 /、/about.php、/contact.php、/home.php 并与静态源码比对，随后产出五页输入点清单收口","id":"render_remaining_pages","op":"doing"}]}
```

