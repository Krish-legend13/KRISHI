# 🔧 GO INSTALLATION TROUBLESHOOTING

## Issue: `go` command not recognized

**Error seen:**
```
go : The term 'go' is not recognized as the name of a cmdlet, function, script file, or operable program.
```

---

## ✅ SOLUTION: Manual Installation (Recommended)

The automated silent install needs admin rights. Let's install it properly:

### **Method 1: Use the Downloaded Installer (Easiest)**

**Step 1:** Double-click this file:
```
C:\Users\Abhishek\AppData\Local\Temp\go-installer.msi
```

**Step 2:** Follow the installation wizard:
- Click "Next"
- Accept the license
- Use default installation path: `C:\Program Files\Go`
- Click "Install"
- Click "Finish"

**Step 3:** **IMPORTANT - Restart PowerShell:**
- Close your current PowerShell window
- Open a **NEW** PowerShell window

**Step 4:** Verify installation:
```powershell
go version
```

**Expected output:**
```
go version go1.21.6 windows/amd64
```

---

### **Method 2: Fresh Download**

If the installer file doesn't work:

**Step 1:** Download Go:
- Open browser: https://go.dev/dl/
- Download: `go1.21.6.windows-amd64.msi` (or latest version)

**Step 2:** Run the installer:
- Double-click the downloaded file
- Follow installation wizard (default settings)
- Complete installation

**Step 3:** Restart PowerShell and test:
```powershell
go version
```

---

## 🎯 After Installation Works

Once `go version` shows the version, continue with:

### **1. Navigate to project:**
```powershell
cd "E:\BGS Hackathon\farmchain-go"
```

### **2. Download dependencies:**
```powershell
go mod download
```

This will download 7 packages (takes ~10 seconds):
```
go: downloading github.com/gin-gonic/gin v1.9.1
go: downloading github.com/golang-jwt/jwt v5.0.0
go: downloading go.mongodb.org/mongo-driver v1.13.1
go: downloading golang.org/x/crypto v0.17.0
go: downloading github.com/joho/godotenv v1.5.1
go: downloading github.com/skip2/go-qrcode v0.0.0
go: downloading github.com/google/uuid v1.5.0
```

### **3. Run the server:**
```powershell
go run main.go
```

**Expected output:**
```
========================================
🚀 FarmChain Backend Server Started!
========================================
📍 Server: http://localhost:5000
📚 API Docs: http://localhost:5000/api/docs
🔗 Blockchain: Active (Demo Mode)
⚡ Language: Go 1.21
========================================
```

### **4. Test in browser:**
- http://localhost:5000/api/health
- http://localhost:5000/api/docs

---

## ❓ Common Issues

### **Issue: "Access denied" during installation**
**Solution:** Run the installer as Administrator:
1. Right-click `go-installer.msi`
2. Select "Run as administrator"
3. Complete installation
4. Restart PowerShell

---

### **Issue: `go version` still not working after install**
**Solutions:**

**A. Restart PowerShell** (most common fix):
- Close current PowerShell window completely
- Open a brand new PowerShell window
- Try `go version` again

**B. Check if Go is actually installed:**
```powershell
Test-Path "C:\Program Files\Go\bin\go.exe"
```

If returns `True`, Go is installed but PATH not updated.

**C. Manually add to PATH (temporary fix):**
```powershell
$env:Path = "C:\Program Files\Go\bin;$env:Path"
go version
```

**D. Check installation location:**
```powershell
Get-ChildItem "C:\Program Files" | Where-Object { $_.Name -like "*Go*" }
```

---

### **Issue: Installer won't run**
**Solution:** Try Chocolatey with admin rights:

**Step 1:** Open PowerShell as Administrator:
- Press Windows key
- Type "PowerShell"
- Right-click "Windows PowerShell"
- Select "Run as administrator"

**Step 2:** Install Go:
```powershell
choco install golang -y
```

**Step 3:** Restart PowerShell (normal, not admin) and test:
```powershell
go version
```

---

### **Issue: `go mod download` fails**
**Possible causes:**

**1. No internet connection:**
- Check your internet
- Try: `go mod download -x` (verbose mode)

**2. Wrong directory:**
- Make sure you're in the project folder:
  ```powershell
  cd "E:\BGS Hackathon\farmchain-go"
  ```

**3. Missing go.mod file:**
- Check if file exists:
  ```powershell
  Test-Path go.mod
  ```

---

### **Issue: Port 5000 already in use**
**Solution:** Change port in `.env` file:

Open `.env` and change:
```
PORT=5000
```
to:
```
PORT=5001
```

Then run again: `go run main.go`

---

## 📞 Quick Verification Commands

Run these to check everything:

```powershell
# Check if Go is installed
go version

# Check if you're in right directory
pwd

# Check if project files exist
ls

# Check if go.mod exists
cat go.mod

# Try downloading dependencies
go mod download

# List downloaded dependencies
go list -m all
```

---

## ✅ Success Checklist

- [ ] `go version` shows: `go version go1.21.6`
- [ ] You're in directory: `E:\BGS Hackathon\farmchain-go`
- [ ] `go mod download` completes without errors
- [ ] `go run main.go` starts the server
- [ ] Browser shows JSON at: http://localhost:5000/api/health

---

## 🎯 If Still Having Issues

**Tell me what you see:**

1. **Run this and show me output:**
   ```powershell
   go version
   pwd
   ls
   ```

2. **Or describe the error:**
   - What command did you run?
   - What error message do you see?
   - Any red error text?

I'll help you fix it! 😊

---

## 💡 Alternative: Use Node.js Backend

If Go installation continues to have issues, remember:

**Your Node.js backend is already 100% complete and working!**

Located at: `E:\BGS Hackathon\farmchain-backend`

To use it:
```powershell
cd "E:\BGS Hackathon\farmchain-backend"
npm install  # If not already done
npm start
```

The Node.js version has all the same features. Go version is just:
- ✅ More secure (but Node.js is fine for hackathon)
- ✅ Faster (but Node.js is fast enough)
- ✅ Easier deployment (but you can deploy Node.js easily too)

**Either backend works perfectly for your hackathon!** 🎉

---

**Let me know once Go installation works, or if you want to stick with Node.js!** 👍
