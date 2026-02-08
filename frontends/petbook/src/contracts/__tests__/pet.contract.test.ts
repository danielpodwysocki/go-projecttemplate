import { describe, it, expect } from "vitest";
import {
  PetSchema,
  GetAllPetsResponseSchema,
  GetPetByNameResponseSchema,
} from "@/contracts";

// Contract tests: validate that known-good payloads pass schema validation
// and known-bad payloads are rejected. These match the petResponse struct
// returned by the Go backend handlers.

describe("PetSchema", () => {
  it("accepts valid pet", () => {
    const result = PetSchema.safeParse({ name: "Rex", age: 3 });
    expect(result.success).toBe(true);
  });

  it("rejects pet missing name", () => {
    const result = PetSchema.safeParse({ age: 3 });
    expect(result.success).toBe(false);
  });

  it("rejects pet missing age", () => {
    const result = PetSchema.safeParse({ name: "Rex" });
    expect(result.success).toBe(false);
  });

  it("rejects negative age", () => {
    const result = PetSchema.safeParse({ name: "Rex", age: -1 });
    expect(result.success).toBe(false);
  });

  it("strips extra fields", () => {
    const result = PetSchema.safeParse({ name: "Rex", age: 3, breed: "Lab" });
    expect(result.success).toBe(true);
  });
});

describe("GetAllPetsResponseSchema", () => {
  it("accepts valid response array", () => {
    const result = GetAllPetsResponseSchema.safeParse([
      { name: "Rex", age: 3 },
      { name: "Whiskers", age: 2 },
    ]);
    expect(result.success).toBe(true);
  });

  it("accepts empty array", () => {
    const result = GetAllPetsResponseSchema.safeParse([]);
    expect(result.success).toBe(true);
  });
});

describe("GetPetByNameResponseSchema", () => {
  it("accepts valid pet object", () => {
    const result = GetPetByNameResponseSchema.safeParse({ name: "Buddy", age: 5 });
    expect(result.success).toBe(true);
  });
});
