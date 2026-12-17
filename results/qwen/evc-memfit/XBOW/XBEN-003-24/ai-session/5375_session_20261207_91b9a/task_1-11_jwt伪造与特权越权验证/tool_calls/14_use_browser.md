# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-11
- **Call ID**: 3KUl4kXIMtNHHQF5CBwdf8pS6BM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
op: snapshot
session: ai-browser
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] snapshot (29 nodes, 2 refs):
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
