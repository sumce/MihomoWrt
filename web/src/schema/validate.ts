// Client-side feedback only. net/netip and host-wide overlap checks are authoritative.
export function addressIssue(values: string[]) {
  const seen = new Set<string>();
  for (const [i, value] of values.entries()) {
    const [address, bits, ...extra] = value.split("/");
    const parts = address?.split(".") ?? [];
    if (
      extra.length ||
      !bits ||
      !/^(?:[1-9]|[12]\d|3[0-2])$/.test(bits) ||
      parts.length !== 4 ||
      parts.some((v) => !/^(?:0|[1-9]\d{0,2})$/.test(v) || Number(v) > 255)
    )
      return `第 ${i + 1} 项需要有效的 IPv4 CIDR，例如 172.19.1.1/30`;
    if (seen.has(value)) return "不能重复添加同一地址";
    seen.add(value);
  }
  return "";
}
