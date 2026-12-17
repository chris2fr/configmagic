#!/usr/bin/env python3
"""Make mobile/shared/chooser.html from the template: inlines branding/icon.svg.
Run from the repository root after changing the template or the icon."""
import base64

icon = base64.b64encode(open("branding/icon.svg", "rb").read()).decode()
tpl = open("mobile/chooser.template.html", encoding="utf-8").read()
open("mobile/shared/chooser.html", "w", encoding="utf-8").write(tpl.replace("@@ICON@@", icon))
print("mobile/shared/chooser.html written")
