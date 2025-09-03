# 🚢 Sailor

**Sailor** is a lightweight tool that keeps your Docker containers automatically up to date.  
When a new image digest is pushed to your container registry (GHCR, Docker Hub, Quay, etc.), Sailor will:

1. **Pull** the latest image,  
2. Stop and remove the old container,  
3. **Recreate** the container with the same configuration (environment, ports, volumes, command),  
4. Start it again — now running the updated image.  

This way your services always run the freshest build without manual intervention.

---

## ✨ Features
- Works with **private and public registries** (GHCR, Docker Hub, Quay, …).  
- **Whitelist mode**: only update the repositories you specify.  
- **Recreate strategy**: containers are replaced with the same settings, ensuring consistency.  
- Optional: **prune old images** to save disk space.  

---

## 📦 Installation & Usage

You can pull and run Sailor directly from Docker Hub:  

```bash
docker run -d \
  --name sailor \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --env-file .env \
  ghcr.io/mts-soft/sailor/sailor:latest
```
Or build it from source:
```bash
git clone https://github.com/your-org/sailor.git
cd sailor
go build -o sailor ./cmd/sailor
./sailor
```

## ⚙️ Configuration
Sailor is configured via environment variables (or a .env file):
```

# Interval between checks (seconds)
SAILOR_INTERVAL=300

# Registry authentication
SAILOR_REGISTRY_URL=ghcr.io
SAILOR_REGISTRY_USER=your-username
SAILOR_REGISTRY_PASS=your-token
SAILOR_AUTH_BEARER=false

# Which images should be watched (comma-separated)
WATCHED_REPOS=ghcr.io/your-org/your-frontend,ghcr.io/your-org/your-backend

# Optional: remove old images after update
SAILOR_PRUNE_IMAGES=false
 
```
## 🖥️ Example Output

```
🚀 Sailor started
Watched repos:
[ghcr.io/your-org/your_image]
Pulling image: ghcr.io/your-org/your_image:dev
```

## License
This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
