# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, search for any browser binary and Python headless libraries","directly_call_identifier":"find_browser_and_python_libs","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo \"=== Searching for browser binaries ===\"\nfind /usr /opt /snap /home -maxdepth 5 -type f \\( -name \"*chrom*\" -o -name \"*firefox*\" -o -name \"*chrome*\" \\) 2\u003e/dev/null | grep -v -E '\\.(so|conf|desktop|png|svg|css|js|html|txt|md|log)$' | head -20\n\necho \"\"\necho \"=== Checking Python headless browser libraries ===\"\npython3 -c \"import selenium; print('selenium:', selenium.__version__)\" 2\u003e/dev/null || echo \"selenium: not installed\"\npython3 -c \"import playwright; print('playwright available')\" 2\u003e/dev/null || echo \"playwright: not installed\"\npython3 -c \"import pyppeteer; print('pyppeteer available')\" 2\u003e/dev/null || echo \"pyppeteer: not installed\"\npython3 -c \"import requests_html; print('requests_html available')\" 2\u003e/dev/null || echo \"requests_html: not installed\"\npython3 -c \"import js2py; print('js2py available')\" 2\u003e/dev/null || echo \"js2py: not installed\"\n\necho \"\"\necho \"=== Checking Node.js ===\"\nwhich node 2\u003e/dev/null \u0026\u0026 node --version 2\u003e/dev/null || echo \"node: not found\"\n\necho \"\"\necho \"=== Checking pip available packages ===\"\npip3 list 2\u003e/dev/null | grep -iE \"selenium|playwright|pyppeteer|requests-html|js2py|splinter|ghost\" | head -10 || echo \"pip3 not available or no matches\"","timeout":15}}
```

