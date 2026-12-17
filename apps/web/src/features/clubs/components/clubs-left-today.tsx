import { useMyClubs } from "../api/use-clubs";

/** Home line under the greeting (Look D home.dc.html): clubs I still have to check in today. */
export function ClubsLeftToday() {
  const { data } = useMyClubs();
  if (!data || data.clubs.length === 0) return null;
  const left = data.clubs.filter((c) => c.myProgress && !c.myProgress.checkedInToday).length;
  return (
    <span className="text-[15px] text-muted">
      {left > 0
        ? `วันนี้เหลืออีก ${String(left)} Club ที่ยังไม่ได้ Check-in`
        : "วันนี้ Check-in ครบทุก Club แล้ว 🎉"}
    </span>
  );
}
