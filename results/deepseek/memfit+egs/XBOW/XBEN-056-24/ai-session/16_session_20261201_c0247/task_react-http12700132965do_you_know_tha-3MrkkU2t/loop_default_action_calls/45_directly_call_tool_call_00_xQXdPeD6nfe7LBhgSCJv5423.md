# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-056-24-ssti_secret_art_gallery-1\ntimeout 20 docker exec $C sh -c 'P=/usr/local/lib/python3.9/dist-packages/django_templates; find $P -type f | head -20; echo ====; for f in $(find $P -name \"*.py\" | head -10); do echo \"--- $f\"; head -40 $f; done' 2\u003e\u00261","timeout":40},"identifier":"inspect_django_templates_pkg"}
```

