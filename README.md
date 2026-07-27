# Byte Pair Encoding

Toy implementation of byte-level Byte Pair Encoding (BPE) in Go.

The encoder starts with a base vocabulary of 256 byte tokens, repeatedly counts
adjacent token pairs, selects the most frequent pair, and appends a merged token
to the vocabulary. The token stream is then rewritten left-to-right using that
new merge.

## Commands

Install module dependencies:

```sh
go mod download
```

Preprocess text by trimming blank lines and joining the remaining lines with
spaces:

```sh
go build ./cmd/preprocess
./preprocess \
  -input-file ./data/test.txt \
  -output-file ./data/preprocessed/test.txt
```

Run BPE training/encoding:

```sh
go build ./cmd/bpe
./bpe \
  -input-file ./data/preprocessed/test.txt \
  -merges 10
```

For a larger run:

```sh
time ./bpe -input-file data/preprocessed/sherlock-canon.txt -merges 1000
```

## Implementation Notes

- The implementation is byte-level, so the initial vocabulary is `0..255`.
- Pairs are represented as `Pair{Left, Right}` instead of concatenated strings,
  which avoids collisions such as `["a", "bc"]` and `["ab", "c"]`.
- Pair tie-breaking is deterministic: when counts are equal, the smaller pair is
  selected.
- Merging is left-to-right and non-overlapping, matching the usual BPE merge
  behavior.
- Pair counting is parallelized by chunking the token stream. Each chunk counts
  local adjacent pairs in a goroutine, with one-token overlap so pairs crossing
  chunk boundaries are still counted.

## Results

Benchmark input:

- `data/preprocessed/sherlock-canon.txt`
- `1000` merge operations
- Start vocabulary size: `256`
- End vocabulary size: `1256`
- Start token size: `3545143`
- End token size: `1192310`
- Compression rate: `0.6637`

Before chunked pair counting:

![Before chunking](fig/before-chunking.png)

After chunked pair counting:

![After chunking](fig/after-chunking.png)

The chunked implementation keeps the same compression result while improving
runtime from `75.93s` to `26.75s`, about a `2.84x` speedup. Throughput improved
from roughly `13 it/s` to `38 it/s`.

## References

- <https://aclanthology.org/P16-1162.pdf>
- <https://aclanthology.org/2023.findings-acl.38.pdf>
- <https://en.wikipedia.org/wiki/Byte-pair_encoding>
- <https://sherlock-holm.es/ascii/>
