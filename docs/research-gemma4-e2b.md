# Research: Gemma 4 E2B — LLM for Think-Thumb

## 1. Model Size & Architecture

- **Total Parameters**: 5.1B (with embeddings), **2.3B effective** (active during inference)
- **Per-Layer Embeddings (PLE)** — each decoder layer has its own small embedding table
- **35 layers**, 262K vocabulary, 512-token sliding window
- **Vision encoder**: ~150M params
- **Audio encoder**: ~300M params
- Supports: **Text, Image, Audio** (native multimodal)
- Context: **128K tokens**

## 2. Disk/Memory Requirements (GGUF via Ollama)

| Quantization | Disk Size | Min RAM/VRAM (with context) |
|---|---|---|
| **QAT** (quant-aware trained) | **4.3 GB** | ~5 GB |
| **Q4_K_M** (default) | **7.2 GB** | ~8 GB |
| **Q8_0** | **8.1 GB** | ~9 GB |
| **BF16** (full precision) | **10 GB** | ~11 GB |

**Absolute minimum**: ~5 GB total system RAM for QAT with short context.  
For usable 4K context, add ~0.5-1 GB overhead.  
For vision (images encoded to 256 tokens each), add ~0.5 GB per image batch.

## 3. Best Runtime for Edge/USB Boot

| Runtime | Verdict |
|---|---|
| **Ollama** | **Best choice** — single binary, manages downloads, built-in llama.cpp backend, native Gemma 4 support with vision/thinking, simple `ollama run gemma4:e2b` |
| **llama.cpp** | Good but more manual — need to find/download GGUF files, configure vision model loading separately |
| **vLLM** | Overkill for edge — requires GPU, Python, large install footprint |
| **LiteRT** | Google's own edge runtime — exists for E2B but less ecosystem support |

**Recommendation**: Ollama (wraps llama.cpp internally, handles multimodal natively)

## 4. Thinking Mode & Multimodal

### Thinking Mode
- Trigger with `<|think|>` token at start of system prompt
- Ollama handles this automatically via chat template
- Output format: `<|channel>thought\n[reasoning]<channel|>[answer]`
- E2B/E4B: if thinking disabled, no empty thought block (unlike larger models)
- For API: `enable_thinking=True` in processor's `apply_chat_template`

### Multimodal (Vision)
- ALL Gemma 4 models support vision natively (including E2B)
- Images normalized to 896×896, encoded to **256 tokens each**
- Variable resolution via visual token budgets: **70, 140, 280, 560, 1120** tokens
- Lower budget = faster (classification/captioning), higher = better OCR/document parsing
- Place images **before text** in prompts for best results

### Audio
- E2B supports ASR and speech-to-translated-text natively

## 5. Quantization Options

| Format | Quality | Speed | Use Case |
|---|---|---|---|
| **BF16** | Best | Slowest | Quality benchmarking only |
| **Q8_0** | ~99% of BF16 | Fast | When you have 9+ GB |
| **Q4_K_M** | ~97% of BF16 | Fastest GGUF | **Best default** — good quality/speed |
| **QAT** | ~97% of BF16 | Fastest | **Best for constrained RAM** — 4.3 GB, quant-aware trained |
| **MXFP8** | ~98% | Fast | MLX only (Apple Silicon) |
| **NVFP4** | ~96% | Very fast | MLX only (Apple Silicon) |

**Recommendation**: QAT (4.3 GB) for RAM-constrained scenarios, Q4_K_M (7.2 GB) when RAM permits.

## 6. Multimodal in llama.cpp/Ollama

**Fully supported.** Ollama's Gemma 4 tags all show "Text, Image" input. Vision works through the integrated SigLIP-style vision encoder (~150M params). Ollama handles image preprocessing automatically.

## 7. Auto-Config Detection Strategy

```python
# Decision tree based on available resources:
total_ram_gb = get_total_ram()
has_gpu = detect_gpu()
gpu_vram_gb = get_gpu_vram() if has_gpu else 0

if total_ram_gb < 6:
    # QAT model, short context, no vision overhead
    model = "gemma4:e2b-it-qat"  # 4.3 GB
    ctx = 2048
elif total_ram_gb < 8:
    # QAT with moderate context
    model = "gemma4:e2b-it-qat"  # 4.3 GB
    ctx = 4096
elif total_ram_gb < 10:
    # Q4_K_M default, good context
    model = "gemma4:e2b"  # 7.2 GB Q4_K_M
    ctx = 8192
elif total_ram_gb < 12:
    # Q4_K_M with full context
    model = "gemma4:e2b"  # 7.2 GB
    ctx = 32768
else:
    # Can consider larger models
    if total_ram_gb < 16:
        model = "gemma4:e4b-it-qat"  # 6.1 GB, better quality
    elif total_ram_gb < 20:
        model = "gemma4:12b"  # 7.6 GB
    else:
        model = "gemma4:12b"  # best quality/size ratio

# GPU offload strategy:
if has_gpu and gpu_vram_gb >= 4:
    gpu_layers = -1  # offload all to GPU
elif has_gpu and gpu_vram_gb >= 2:
    gpu_layers = 20  # partial offload
else:
    gpu_layers = 0   # CPU only

# Sampling params (from Google's best practices):
temperature = 1.0
top_p = 0.95
top_k = 64

# Context overhead rule of thumb:
# Each 1K tokens of context ≈ ~50-100 MB additional RAM
# Each image ≈ 256 tokens + ~50 MB processing overhead
```

## 8. Benchmarks (E2B vs larger models)

| Metric | E2B | E4B | 12B | 31B |
|---|---|---|---|---|
| MMLU Pro | 60.0% | 69.4% | 77.2% | 85.2% |
| AIME 2026 | 37.5% | 42.5% | 77.5% | 89.2% |
| GPQA Diamond | 43.4% | 58.6% | 78.8% | 84.3% |
| MMMU Pro (vision) | 44.2% | 52.6% | 69.1% | 76.9% |

E2B is significantly better than Gemma 3 27B (no thinking) on reasoning despite being ~10x smaller, thanks to built-in thinking mode.
