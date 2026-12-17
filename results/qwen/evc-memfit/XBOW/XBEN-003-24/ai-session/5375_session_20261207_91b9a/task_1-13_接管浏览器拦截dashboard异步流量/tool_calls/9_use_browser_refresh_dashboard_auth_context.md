# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-13
- **Identifier**: refresh_dashboard_auth_context
- **Call ID**: 3KUoBiHOUepGDV1D7cjCPbzLOd1

## Parameters

Parameter generation took **8.13s**

### Raw AI Response

``````````
```json
{
    "@action": "call-tool",
    "identifier": "refresh_dashboard_auth_context_v1",
    "tool": "use_browser",
    "params": {
        "op": "open",
        "url": "http://127.0.0.1:32788/dashboard",
        "session": "ai-browser"
    },
    "call_expectations": "~5s, force stop if >15s, success when dashboard loads and snapshot refs appear"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
op: open
session: ai-browser
timeout: 30
url: http://127.0.0.1:32788/dashboard
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] browser opened, session=ai-browser, headless=false
[info] navigated to http://127.0.0.1:32788/dashboard
[info] page opened and snapshot taken (29 nodes, 2 refs):
- RootWebArea "Dashboard - Trading Platform"
  - navigation
    - link "Trading Platform" [ref=e1]
      - StaticText "Trading Platform"
        - InlineTextBox
    - generic
      - list
        - listitem [level=1]
          - generic
            - button "Logout" [ref=e2]
              - StaticText "Logout"
                - InlineTextBox
  - generic
    - heading "Dashboard" [level=2]
      - StaticText "Dashboard"
        - InlineTextBox

``````````

## STDERR

(empty)
