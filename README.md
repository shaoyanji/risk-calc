## 📝 Project History

This project emerged from debugging Nushell's IR compiler limitations. Initial attempts to implement the Shoelace formula entirely in Nushell failed due to closure capture issues in version 1.x. The solution was a **polyglot pipeline**:
1. **Go** generates the data.
2. **Nushell** orchestrates the flow (parsing, piping).
3. **Awk** handles the numerical loop (where it's fastest and most reliable).

## 📄 License

MIT License. See `LICENSE` for details.

---
*"The drift between stars is where the math lives."* 🌌
