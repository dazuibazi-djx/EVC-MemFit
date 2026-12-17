# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"flask_debug_and_png_steg","next_movements":[{"id":"check_flask_debug_leak","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"trigger_500_error\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Send extremely long url parameter to trigger 500 error and reveal Flask debug mode source code\",\"depends_on\":[]},{\"call_id\":\"check_png_metadata\",\"tool_name\":\"bash\",\"call_intent\":\"Check large PNG files for EXIF/steganographic flag data using strings and file commands\",\"depends_on\":[]}]"}
```

