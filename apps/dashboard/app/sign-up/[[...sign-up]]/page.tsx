import { SignUp } from "@clerk/nextjs"

export default function SignUpPage() {
  return (
    <div className="dash-grid flex min-h-svh items-center justify-center px-4 py-12">
      <div className="w-full max-w-sm">
        <div className="mb-6 text-center">
          <p className="font-heading text-xl">cove</p>
          <p className="mt-1 text-sm text-muted-foreground">Create your admin account</p>
        </div>
        <SignUp />
      </div>
    </div>
  )
}
