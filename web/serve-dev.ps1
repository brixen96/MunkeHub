# Dev server launcher — cwd MUST be web/ (vue-cli resolves vueMajor from cwd).
Set-Location $PSScriptRoot
$env:MUNKEHUB_API = 'http://localhost:4711'
npx vue-cli-service serve --port 8081