#!/usr/bin/env python3
"""Build a minimal but genuinely valid .docx for the upload tests."""
import sys
import zipfile

paragraphs = [
    "Ada Lovelace - Software Engineer",
    "Skills: Go, PostgreSQL, Kubernetes, Docker",
    "Built REST APIs with Go and deployed them on Kubernetes.",
    "Education: University of Lisbon, MSc Computer Science",
]

body = "".join(
    "<w:p><w:r><w:t>"
    + p.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
    + "</w:t></w:r></w:p>"
    for p in paragraphs
)
document = (
    '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>'
    '<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">'
    "<w:body>" + body + "</w:body></w:document>"
)

with zipfile.ZipFile(sys.argv[1], "w", zipfile.ZIP_DEFLATED) as archive:
    archive.writestr(
        "[Content_Types].xml",
        '<?xml version="1.0" encoding="UTF-8"?>'
        '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">'
        '<Default Extension="xml" ContentType="application/xml"/>'
        '<Override PartName="/word/document.xml" '
        'ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>'
        "</Types>",
    )
    archive.writestr(
        "_rels/.rels",
        '<?xml version="1.0" encoding="UTF-8"?>'
        '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">'
        '<Relationship Id="rId1" '
        'Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" '
        'Target="word/document.xml"/></Relationships>',
    )
    archive.writestr("word/document.xml", document)
print(sys.argv[1])
