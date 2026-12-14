import { useRef, useState } from "react";
import { Download, FileText, Trash2, Upload } from "lucide-react";
import { Panel, PanelHeader } from "../ui/Panel";
import { Badge } from "../ui/Badge";
import EmptyState from "../ui/EmptyState";
import Spinner from "../ui/Spinner";
import { InlineError, SuccessNote } from "../ui/AsyncStates";
import {
  cvDownloadURL,
  deleteCV,
  errorMessage,
  uploadCV,
  type CV,
} from "../../lib/api";
import { formatBytes, relativeTime } from "../../lib/format";

const ACCEPT = ".pdf,.docx,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document";

const statusMeta: Record<CV["extraction_status"], { label: string; tone: "emerald" | "amber" | "rose" }> = {
  complete: { label: "Text extracted", tone: "emerald" },
  pending: { label: "Extraction pending", tone: "amber" },
  failed: { label: "Extraction failed", tone: "rose" },
};

/** Uploaded CVs: list, upload, download and delete. */
export function CVSection({ cvs, onChanged }: { cvs: CV[]; onChanged: () => void }) {
  const [file, setFile] = useState<File | null>(null);
  const [uploading, setUploading] = useState(false);
  const [deletingID, setDeletingID] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (!file) {
      setError("Choose a PDF or DOCX file first.");
      return;
    }
    setUploading(true);
    setError(null);
    setNotice(null);
    try {
      const result = await uploadCV(file);
      const skills =
        result.extracted_skills.length > 0
          ? ` Skills recognised: ${result.extracted_skills.join(", ")}.`
          : " No new skills were recognised in this document.";
      setNotice(`${result.cv.original_name} uploaded.${skills}`);
      setFile(null);
      if (inputRef.current) inputRef.current.value = "";
      onChanged();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setUploading(false);
    }
  }

  async function remove(cv: CV) {
    if (!window.confirm(`Delete ${cv.original_name}? Applications that used it keep their record.`))
      return;
    setDeletingID(cv.id);
    setError(null);
    setNotice(null);
    try {
      await deleteCV(cv.id);
      setNotice(`${cv.original_name} deleted.`);
      onChanged();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setDeletingID(null);
    }
  }

  return (
    <Panel>
      <PanelHeader
        title="CVs"
        description="Upload a PDF or DOCX — up to 5 MB — to apply with and to extract skills from."
        action={cvs.length > 0 ? <Badge tone="slate">{cvs.length} on file</Badge> : null}
      />

      {notice ? <SuccessNote>{notice}</SuccessNote> : null}
      {error ? <InlineError>{error}</InlineError> : null}

      <form onSubmit={submit} className="mb-5 space-y-3" noValidate>
        <input
          ref={inputRef}
          type="file"
          name="file"
          accept={ACCEPT}
          onChange={(event) => {
            setFile(event.target.files?.[0] ?? null);
            setError(null);
          }}
          className="block w-full cursor-pointer rounded-lg border border-dashed border-white/15 bg-white/2 px-4 py-3 text-sm text-slate-300 file:mr-3 file:cursor-pointer file:rounded-md file:border-0 file:bg-white/8 file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-slate-200"
        />
        <div className="flex flex-wrap items-center gap-3">
          <button
            type="submit"
            disabled={uploading || !file}
            className="btn-primary disabled:cursor-not-allowed disabled:opacity-60"
          >
            {uploading ? <Spinner label="Uploading…" /> : <Upload className="h-4 w-4" aria-hidden="true" />}
            Upload CV
          </button>
          <span className="text-xs text-slate-500">PDF or DOCX, maximum 5 MB.</span>
        </div>
      </form>

      {cvs.length === 0 ? (
        <EmptyState
          icon={<FileText className="h-5 w-5" aria-hidden="true" />}
          title="No CV on file"
          description="Upload your CV to apply for roles in one click and to have your skills recognised automatically."
        />
      ) : (
        <ul className="space-y-3">
          {cvs.map((cv) => {
            const meta = statusMeta[cv.extraction_status];
            const isDeleting = deletingID === cv.id;
            return (
              <li
                key={cv.id}
                className="flex flex-wrap items-center gap-3 rounded-lg border border-white/8 bg-white/2 px-4 py-3"
              >
                <FileText className="h-4 w-4 shrink-0 text-slate-500" aria-hidden="true" />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium text-slate-100">{cv.original_name}</p>
                  <p className="mt-0.5 text-xs text-slate-500">
                    {formatBytes(cv.size_bytes)} · uploaded {relativeTime(cv.created_at)}
                  </p>
                  {cv.extraction_status === "failed" && cv.extraction_error ? (
                    <p className="mt-1 text-xs text-rose-300">{cv.extraction_error}</p>
                  ) : null}
                </div>
                <Badge tone={meta.tone}>{meta.label}</Badge>
                <a
                  href={cvDownloadURL(cv.id)}
                  className="inline-flex items-center gap-1.5 rounded-md border border-white/10 bg-white/3 px-3 py-1.5 text-xs font-semibold text-slate-200 transition hover:border-white/25"
                >
                  <Download className="h-3.5 w-3.5" aria-hidden="true" />
                  Download
                </a>
                <button
                  type="button"
                  onClick={() => remove(cv)}
                  disabled={isDeleting}
                  className="inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-xs font-semibold text-slate-400 transition hover:text-rose-300 disabled:opacity-60"
                >
                  <Trash2 className="h-3.5 w-3.5" aria-hidden="true" />
                  {isDeleting ? "Deleting…" : "Delete"}
                </button>
              </li>
            );
          })}
        </ul>
      )}
    </Panel>
  );
}
