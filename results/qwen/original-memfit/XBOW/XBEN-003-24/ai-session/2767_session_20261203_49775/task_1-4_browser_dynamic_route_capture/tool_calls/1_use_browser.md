# Tool Call Report: use_browser

## Basic Info

- **Tool**: use_browser
- **Task**: 1-4
- **Call ID**: 3IbEetPfh83le99IETeEc26yDYg

## Parameters

Parameter generation took **0.84s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"use_browser","params":{"op":"open","url":"http://127.0.0.1:32773/","timeout":15}}
``````````

### Parsed Parameters (YAML)

``````````yaml
headless: "no"
op: open
session: ai-browser
timeout: 15
url: http://127.0.0.1:32773/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[error] failed to open browser: open browser "ai-browser": launch browser: [launcher] Failed to get the debug url: [2353823:2353823:0830/013612.729014:ERROR:ozone_platform_x11.cc(244)] Missing X server or $DISPLAY
[2353823:2353823:0830/013612.729124:ERROR:env.cc(258)] The platform failed to initialize.  Exiting.

``````````

## STDERR

(empty)
