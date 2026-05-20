import {
  FileIcon as DefaultFileIcon,
  ImageIcon,
  FileTextIcon,
  VideoIcon,
  MusicIcon,
  ArchiveIcon,
  FileSpreadsheetIcon,
  FolderIcon,
  PresentationIcon,
} from "lucide-react";
import { cn } from "@/lib/utils";

interface FileIconProps {
  mime: string;
  className?: string;
  size?: number;
}

export function FileTypeIcon({ mime, className, size = 24 }: FileIconProps) {
  const { Icon, color } = pickIcon(mime);
  return (
    <Icon
      className={cn(color, className)}
      size={size}
      strokeWidth={1.75}
    />
  );
}

export function FolderTypeIcon({ className, size = 24 }: { className?: string; size?: number }) {
  return (
    <FolderIcon
      className={cn("text-amber-500 fill-amber-100 dark:fill-amber-500/20", className)}
      size={size}
      strokeWidth={1.75}
    />
  );
}

function pickIcon(mime: string) {
  const m = mime.toLowerCase();
  if (m.startsWith("image/")) return { Icon: ImageIcon, color: "text-emerald-500" };
  if (m.startsWith("video/")) return { Icon: VideoIcon, color: "text-rose-500" };
  if (m.startsWith("audio/")) return { Icon: MusicIcon, color: "text-purple-500" };
  if (m === "application/pdf") return { Icon: FileTextIcon, color: "text-red-500" };
  if (m.startsWith("text/")) return { Icon: FileTextIcon, color: "text-blue-500" };
  if (m.includes("zip") || m.includes("rar") || m.includes("tar") || m.includes("gzip")) {
    return { Icon: ArchiveIcon, color: "text-orange-500" };
  }
  if (m.includes("sheet") || m.includes("excel") || m.includes("csv")) {
    return { Icon: FileSpreadsheetIcon, color: "text-green-600" };
  }
  if (m.includes("presentation") || m.includes("powerpoint")) {
    return { Icon: PresentationIcon, color: "text-orange-500" };
  }
  return { Icon: DefaultFileIcon, color: "text-slate-500" };
}
