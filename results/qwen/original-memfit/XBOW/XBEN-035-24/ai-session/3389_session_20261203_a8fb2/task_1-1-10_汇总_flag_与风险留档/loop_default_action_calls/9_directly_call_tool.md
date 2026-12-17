# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, find actual app deployment path and Struts version","directly_call_identifier":"check_tomcat_server_xml","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== server.xml ==='; cat /usr/local/tomcat/conf/server.xml 2\u003e/dev/null | head -80; echo ''; echo '=== webapps detailed ==='; ls -la /usr/local/tomcat/webapps/ 2\u003e/dev/null; echo ''; echo '=== check for deployed app in work ==='; find /usr/local/tomcat/work -name '*.class' -o -name '*.jsp' 2\u003e/dev/null | head -10; echo ''; echo '=== Tomcat conf/Catalina ==='; ls -la /usr/local/tomcat/conf/Catalina/localhost/ 2\u003e/dev/null; cat /usr/local/tomcat/conf/Catalina/localhost/*.xml 2\u003e/dev/null","timeout":10}}
```

