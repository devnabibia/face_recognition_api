export interface AuthResponse {
  token: string;
  token_type: "Bearer";
  expires_in: number;
}
export interface UserProfile {
  id: number;
  name: string;
  email: string;
  entries: number;
  joined: string;
}
export interface RecognitionFace {
  top_row: number;
  left_col: number;
  bottom_row: number;
  right_col: number;
}
export interface RecognitionResponse {
  provider: "opencv";
  faces_detected: number;
  faces: RecognitionFace[];
}
/** A persisted recognition attempt owned by the authenticated account. */
export interface RecognitionEvent { id: number; provider: string; status: string; created_at: string; }
export interface RecognitionHistory { events: RecognitionEvent[]; }
export interface BiometricConsent { granted: boolean; purpose: "identity_verification"; consent_version?: string; granted_at?: string; }
export interface ClientOptions {
  baseUrl: string;
  token?: string;
}
export class SmartBrainClient {
  private token?: string;
  constructor(private readonly options: ClientOptions) { this.token = options.token; }
  setToken(token?: string): void { this.token = token; }
  async register(input: { name: string; email: string; password: string }): Promise<AuthResponse> {
    const result = await this.request<AuthResponse>("/api/v1/auth/register", { method: "POST", body: JSON.stringify(input) });
    this.token = result.token;
    return result;
  }
  async login(input: { email: string; password: string }): Promise<AuthResponse> {
    const result = await this.request<AuthResponse>("/api/v1/auth/login", { method: "POST", body: JSON.stringify(input) });
    this.token = result.token;
    return result;
  }
  async profile(): Promise<UserProfile> { return this.request<UserProfile>("/api/v1/profile"); }
  async history(): Promise<RecognitionHistory> { return this.request<RecognitionHistory>("/api/v1/recognitions"); }
  async biometricConsent(): Promise<BiometricConsent> { return this.request<BiometricConsent>("/api/v1/biometric-consent"); }
  async grantBiometricConsent(): Promise<BiometricConsent> { return this.request<BiometricConsent>("/api/v1/biometric-consent", { method: "PUT", body: JSON.stringify({ consent: true, consent_version: "2026-12-06-v1" }) }); }
  async revokeBiometricConsent(): Promise<BiometricConsent> { return this.request<BiometricConsent>("/api/v1/biometric-consent", { method: "DELETE" }); }
  async recognize(image: Blob): Promise<RecognitionResponse> {
    const form = new FormData();
    form.append("file", image, "upload");
    return this.request<RecognitionResponse>("/api/v1/recognitions", { method: "POST", body: form });
  }
  private async request<T>(path: string, init: RequestInit = {}): Promise<T> {
    const headers = new Headers(init.headers);
    if (init.body && !(init.body instanceof FormData)) headers.set("Content-Type", "application/json");
    if (this.token) headers.set("Authorization", `Bearer ${this.token}`);
    const response = await fetch(new URL(path, this.options.baseUrl), { ...init, headers });
    const payload: unknown = await response.json().catch(() => ({}));
    if (!response.ok) {
      const message = typeof payload === "object" && payload !== null && "error" in payload
        ? String((payload as { error: unknown }).error) : `Request failed (${response.status})`;
      throw new Error(message);
    }
    return payload as T;
  }
}
