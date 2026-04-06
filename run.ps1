# 1. Frontend bauen
Write-Host "--- Baue Frontend ---" -ForegroundColor Cyan
cd frontend
npm run build

# 2. Zurück und Go starten
Write-Host "--- Starte Go Backend ---" -ForegroundColor Green
cd ..
go run main.go