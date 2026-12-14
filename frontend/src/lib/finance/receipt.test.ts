import { describe, expect, test } from "vitest";
import { formatBytes, maxReceiptBytes, receiptProblem } from "./receipt";

describe("receiptProblem", () => {
    const pdf = { name: "a.pdf", type: "application/pdf", size: 1000 };

    test("accepts a PDF, a JPEG and a PNG up to 10 MB", () => {
        expect(receiptProblem(pdf)).toBeNull();
        expect(receiptProblem({ ...pdf, type: "image/jpeg" })).toBeNull();
        expect(
            receiptProblem({
                ...pdf,
                type: "image/png",
                size: maxReceiptBytes,
            }),
        ).toBeNull();
    });

    test("refuses other types, big files and empty files", () => {
        expect(receiptProblem({ ...pdf, type: "text/plain" })).toMatch(
            /not a PDF/,
        );
        expect(receiptProblem({ ...pdf, size: maxReceiptBytes + 1 })).toMatch(
            /10 MB/,
        );
        expect(receiptProblem({ ...pdf, size: 0 })).toMatch(/empty/);
    });
});

describe("formatBytes", () => {
    test("writes bytes, KB and MB", () => {
        expect(formatBytes(512)).toBe("512 B");
        expect(formatBytes(186_368)).toBe("182 KB");
        expect(formatBytes(1_468_006)).toBe("1.4 MB");
    });
});
