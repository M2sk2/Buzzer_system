Stop-Process -Name "almjles_game1" -ErrorAction SilentlyContinue
Stop-Process -Name "cloudflared" -ErrorAction SilentlyContinue

Start-Process -FilePath "C:\Users\Admin\Desktop\GameShow\almjles_game1.exe" -WindowStyle Hidden
Start-Process -FilePath "cloudflared" -ArgumentList "tunnel --url http://localhost:8081" -RedirectStandardError "C:\Users\Admin\Desktop\GameShow\game_link.txt" -WindowStyle Hidden