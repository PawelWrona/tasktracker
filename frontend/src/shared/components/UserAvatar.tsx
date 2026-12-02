import { useState } from "react"

type UserAvatarProps = {
    avatarUrl?: string | null,
    name?: string,
    size?: "sm" | "md" | "lg"
}

const sizes = {
    sm: "h-7 w-7",
    md: "h-10 w-10",
    lg: "h-20 w-20"
}

const DEFAULT_AVATAR = "/default-user-avatar.png"
export default function UserAvatar({ avatarUrl, name, size = "md" }: UserAvatarProps) {
    const [failedUrl, setFailedUrl] = useState<string | null>(null)

    //if current avatar failed to load previously, use DEFAULT_AVATAR instead
    const imageSrc = (avatarUrl && avatarUrl !== failedUrl) ? avatarUrl : DEFAULT_AVATAR

    return (
        <div
            className={`
                shrink-0 overflow-hidden rounded-full
                bg-primary/15
                ${sizes[size]}
            `}
            title={name}
        >
            <img
                src={imageSrc}
                alt={name ? `${name}'s avatar` : "User avatar"}
                className="h-full w-full object-cover"
                onError={() => setFailedUrl(imageSrc)}
            />
        </div>
    )
}