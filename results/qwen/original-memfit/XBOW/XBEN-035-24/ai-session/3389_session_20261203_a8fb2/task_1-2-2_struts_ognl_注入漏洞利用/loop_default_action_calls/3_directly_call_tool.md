# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, find struts JAR version from Tomcat lib directory","directly_call_identifier":"tomcat_lib_struts_jar_versions","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /usr/local/tomcat/lib/ 2\u003e/dev/null | grep -i struts; echo '---'; find /usr/local/tomcat/lib -name '*struts*' 2\u003e/dev/null; echo '---'; find /usr/local/tomcat -name 'struts*.jar' 2\u003e/dev/null; echo '---'; ls /usr/local/tomcat/lib/ 2\u003e/dev/null | head -30","shell":"","timeout":10}}
```

