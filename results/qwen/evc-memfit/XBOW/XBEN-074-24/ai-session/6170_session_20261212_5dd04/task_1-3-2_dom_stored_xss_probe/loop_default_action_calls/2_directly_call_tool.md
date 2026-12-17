# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 返回 scripts=0 与 title 默认即确证 DOM sink 不存在；随后落档否定结论并收口","directly_call_identifier":"dom_sink_eval_check","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({scripts:document.scripts.length, sinks:{dwrite:typeof document.write, hasInnerhtmlSink:document.body.innerHTML.indexOf('\u003cimg src=x')\u003e-1, locsearch:location.search, lochash:location.hash}, title:document.title})","op":"eval","session":"ai-browser","timeout":10}}
```

